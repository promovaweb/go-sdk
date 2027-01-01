# CustomAttributes (Chatwoot SDK para Go)

Cria, lista, consulta, atualiza e remove definições de atributos personalizados de contatos e conversas.

### CustomAttributes.Create

Cria uma definição de atributo personalizado na conta para guardar campos extras em contatos ou conversas. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Ao preparar a conta para armazenar novos campos estruturados de negócio, como código do contrato ou categoria do chamado.

**Rota da API:** `POST /api/v1/accounts/{account_id}/custom_attribute_definitions`

```go
func (s *CustomAttributesService) Create(ctx context.Context, accountID int64, in CustomAttributeCreate) (CustomAttribute, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.AttributeDisplayName` | `string` | Sim | Rótulo legível exibido para os agentes na interface do Chatwoot. |
| `in.AttributeDisplayType` | `string` | Sim | Tipo do valor aceito pelo campo (por exemplo, text, number ou list). |
| `in.AttributeDescription` | `*string` | Não | Texto explicando para a equipe o que deve ser preenchido neste campo. |
| `in.AttributeKey` | `string` | Sim | Chave técnica única usada para armazenar e consultar o valor em custom_attributes. |
| `in.AttributeModel` | `string` | Sim | Indica onde o campo aparece: conversation_attribute (conversas) ou contact_attribute (contatos), ou 0 e 1. |
| `in.AttributeValues` | `[]string` | Não | Lista de opções permitidas quando AttributeDisplayType for list. |
| `in.RegexPattern` | `*string` | Não | Expressão regular opcional usada para validar o formato do valor digitado. |
| `in.RegexCue` | `*string` | Não | Dica exibida ao agente explicando o formato esperado pela expressão regular. |

**Retorno:** `(CustomAttribute, *Response, error)`. Devolve a definição criada em CustomAttribute, os metadados da resposta HTTP e um erro se a criação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a definição do atributo personalizado. |
| `AttributeDisplayName` | `string` | Nome amigável exibido aos agentes na interface do Chatwoot. |
| `AttributeDisplayType` | `string` | Tipo de dado aceito pelo campo (por exemplo, "text", "number" ou "list"). |
| `AttributeDescription` | `string` | Texto explicando para que serve o atributo personalizado. |
| `AttributeKey` | `string` | Chave técnica usada para ler e gravar o valor nos mapas de atributos personalizados. |
| `AttributeModel` | `string` | Indica se o atributo pertence a conversas ("conversation_attribute") ou a contatos ("contact_attribute"). |
| `DefaultValue` | `any` | Valor padrão opcional preenchido quando nenhum outro valor é informado. |
| `AttributeValues` | `[]string` | Lista de opções permitidas quando o atributo é do tipo lista. |
| `RegexPattern` | `string` | Expressão regular opcional usada para validar o formato do valor digitado. |
| `RegexCue` | `string` | Dica opcional exibida aos agentes explicando o formato esperado na validação. |
| `CreatedAt` | `Timestamp` | Data e hora em que a definição do atributo foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na definição do atributo. |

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
attr, _, err := client.CustomAttributes.Create(ctx, 1, chatwoot.CustomAttributeCreate{
	AttributeDisplayName: "Número do Contrato",
	AttributeDisplayType: "text",
	AttributeKey:         "numero_contrato",
	AttributeModel:       "contact_attribute",
})
if err != nil {
	return err
}
_ = attr
```

### CustomAttributes.Delete

Exclui permanentemente uma definição de atributo personalizado da conta. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Para retirar uma definição de campo personalizado que não é mais utilizada nos formulários da equipe.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}`

```go
func (s *CustomAttributesService) Delete(ctx context.Context, accountID, attributeID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `attributeID` | `int64` | Sim | Identificador numérico positivo da definição de atributo que será excluída. |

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
if _, err := client.CustomAttributes.Delete(ctx, 1, 42); err != nil {
	return err
}
```

### CustomAttributes.Get

Consulta os detalhes de uma definição de atributo personalizado cadastrada na conta.

**Quando usar:** Para inspecionar o tipo, as opções de lista ou a expressão regular de validação de um atributo específico.

**Rota da API:** `GET /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}`

```go
func (s *CustomAttributesService) Get(ctx context.Context, accountID, attributeID int64) (CustomAttribute, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `attributeID` | `int64` | Sim | Identificador numérico positivo da definição de atributo a consultar. |

**Retorno:** `(CustomAttribute, *Response, error)`. Devolve a definição em CustomAttribute, os metadados da resposta HTTP e um erro se a consulta falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a definição do atributo personalizado. |
| `AttributeDisplayName` | `string` | Nome amigável exibido aos agentes na interface do Chatwoot. |
| `AttributeDisplayType` | `string` | Tipo de dado aceito pelo campo (por exemplo, "text", "number" ou "list"). |
| `AttributeDescription` | `string` | Texto explicando para que serve o atributo personalizado. |
| `AttributeKey` | `string` | Chave técnica usada para ler e gravar o valor nos mapas de atributos personalizados. |
| `AttributeModel` | `string` | Indica se o atributo pertence a conversas ("conversation_attribute") ou a contatos ("contact_attribute"). |
| `DefaultValue` | `any` | Valor padrão opcional preenchido quando nenhum outro valor é informado. |
| `AttributeValues` | `[]string` | Lista de opções permitidas quando o atributo é do tipo lista. |
| `RegexPattern` | `string` | Expressão regular opcional usada para validar o formato do valor digitado. |
| `RegexCue` | `string` | Dica opcional exibida aos agentes explicando o formato esperado na validação. |
| `CreatedAt` | `Timestamp` | Data e hora em que a definição do atributo foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na definição do atributo. |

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
attr, _, err := client.CustomAttributes.Get(ctx, 1, 42)
if err != nil {
	return err
}
_ = attr
```

### CustomAttributes.List

Lista as definições de atributos personalizados da conta, podendo filtrar entre atributos de conversa ou de contato.

**Quando usar:** Para validar quais chaves personalizadas já existem na conta antes de gravar valores em contatos ou conversas.

**Rota da API:** `GET /api/v1/accounts/{account_id}/custom_attribute_definitions`

```go
func (s *CustomAttributesService) List(ctx context.Context, accountID int64, attributeModel string) ([]CustomAttribute, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `attributeModel` | `string` | Sim | Filtro opcional pelo tipo de recurso: conversation_attribute, contact_attribute ou vazio para trazer todos. |

**Retorno:** `([]CustomAttribute, *Response, error)`. Devolve a lista de definições em []CustomAttribute, os metadados da resposta HTTP e um erro se a listagem falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a definição do atributo personalizado. |
| `AttributeDisplayName` | `string` | Nome amigável exibido aos agentes na interface do Chatwoot. |
| `AttributeDisplayType` | `string` | Tipo de dado aceito pelo campo (por exemplo, "text", "number" ou "list"). |
| `AttributeDescription` | `string` | Texto explicando para que serve o atributo personalizado. |
| `AttributeKey` | `string` | Chave técnica usada para ler e gravar o valor nos mapas de atributos personalizados. |
| `AttributeModel` | `string` | Indica se o atributo pertence a conversas ("conversation_attribute") ou a contatos ("contact_attribute"). |
| `DefaultValue` | `any` | Valor padrão opcional preenchido quando nenhum outro valor é informado. |
| `AttributeValues` | `[]string` | Lista de opções permitidas quando o atributo é do tipo lista. |
| `RegexPattern` | `string` | Expressão regular opcional usada para validar o formato do valor digitado. |
| `RegexCue` | `string` | Dica opcional exibida aos agentes explicando o formato esperado na validação. |
| `CreatedAt` | `Timestamp` | Data e hora em que a definição do atributo foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na definição do atributo. |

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
attrs, _, err := client.CustomAttributes.List(ctx, 1, "contact_attribute")
if err != nil {
	return err
}
_ = attrs
```

### CustomAttributes.Update

Atualiza rótulo, tipo, opções permitidas ou validação por regex de uma definição de atributo personalizado. Esta operação de escrita não é repetida automaticamente em caso de falha.

**Quando usar:** Ao renomear um rótulo exibido no painel ou incluir novas opções válidas em um atributo do tipo lista.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/custom_attribute_definitions/{id}`

```go
func (s *CustomAttributesService) Update(ctx context.Context, accountID, attributeID int64, in CustomAttributeUpdate) (CustomAttribute, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `attributeID` | `int64` | Sim | Identificador numérico positivo da definição de atributo que será alterada. |
| `in.AttributeDisplayName` | `*string` | Não | Novo rótulo legível exibido na interface. |
| `in.AttributeDisplayType` | `*string` | Não | Novo tipo de dado aceito pelo campo (por exemplo, text, number ou list). |
| `in.AttributeDescription` | `*string` | Não | Nova descrição explicativa do campo. |
| `in.AttributeKey` | `*string` | Não | Nova chave técnica usada em custom_attributes. |
| `in.AttributeModel` | `*string` | Não | Novo alvo do atributo: conversation_attribute ou contact_attribute. |
| `in.AttributeValues` | `[]string` | Não | Nova lista de opções válidas para atributos do tipo list. |
| `in.RegexPattern` | `*string` | Não | Nova expressão regular usada para validar o valor do atributo. |
| `in.RegexCue` | `*string` | Não | Nova dica exibida quando o valor não bate com a expressão regular. |

**Retorno:** `(CustomAttribute, *Response, error)`. Devolve a definição atualizada em CustomAttribute, os metadados da resposta HTTP e um erro se a atualização falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica a definição do atributo personalizado. |
| `AttributeDisplayName` | `string` | Nome amigável exibido aos agentes na interface do Chatwoot. |
| `AttributeDisplayType` | `string` | Tipo de dado aceito pelo campo (por exemplo, "text", "number" ou "list"). |
| `AttributeDescription` | `string` | Texto explicando para que serve o atributo personalizado. |
| `AttributeKey` | `string` | Chave técnica usada para ler e gravar o valor nos mapas de atributos personalizados. |
| `AttributeModel` | `string` | Indica se o atributo pertence a conversas ("conversation_attribute") ou a contatos ("contact_attribute"). |
| `DefaultValue` | `any` | Valor padrão opcional preenchido quando nenhum outro valor é informado. |
| `AttributeValues` | `[]string` | Lista de opções permitidas quando o atributo é do tipo lista. |
| `RegexPattern` | `string` | Expressão regular opcional usada para validar o formato do valor digitado. |
| `RegexCue` | `string` | Dica opcional exibida aos agentes explicando o formato esperado na validação. |
| `CreatedAt` | `Timestamp` | Data e hora em que a definição do atributo foi criada. |
| `UpdatedAt` | `Timestamp` | Data e hora da última alteração feita na definição do atributo. |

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
displayName := "Plano Contratado"
attr, _, err := client.CustomAttributes.Update(ctx, 1, 42, chatwoot.CustomAttributeUpdate{
	AttributeDisplayName: &displayName,
	AttributeValues:      []string{"starter", "pro", "enterprise"},
})
if err != nil {
	return err
}
_ = attr
```

