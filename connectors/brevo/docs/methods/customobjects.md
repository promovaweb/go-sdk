# CustomObjects (Brevo SDK para Go)

Cria e gerencia registros de objetos personalizados cadastrados na conta Brevo.

### CustomObjects.DeleteBatch

Exclui permanentemente até 1000 registros de um objeto personalizado em lote, de forma assíncrona. Esta ação não pode ser desfeita e exige o recurso de objetos personalizados habilitado na conta.

**Quando usar:** Limpar em massa dados obsoletos de uma entidade personalizada após cancelamento ou expurgo periódico.

**Rota da API:** `POST /objects/{object_type}/batch/delete`

```go
func (s *CustomObjectsService) DeleteBatch(ctx context.Context, objectType string, req CustomObjectDeleteBatchParams) (CustomObjectUpsertBatchResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `objectType` | `string` | Sim | Nome do tipo de objeto personalizado cujos registros serão excluídos. |
| `req.Identifiers.IDs` | `[]int64` | Não | Lista de identificadores internos da Brevo dos registros que serão removidos. |
| `req.Identifiers.ExtIDs` | `[]string` | Não | Lista de identificadores externos (do seu sistema) dos registros que serão removidos. |

**Retorno:** `(CustomObjectUpsertBatchResult, *Response, error)`. Devolve os dados do processamento em lote criado pela Brevo, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem de confirmação ou orientação retornada pela API sobre o recebimento do lote. |
| `ProcessID` | `int64` | Identificador único do processo em segundo plano usado para acompanhar o andamento do lote. |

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
res, _, err := client.CustomObjects.DeleteBatch(ctx, "assinaturas", brevo.CustomObjectDeleteBatchParams{
	Identifiers: &brevo.CustomObjectDeleteBatchParamsIdentifiers{
		ExtIDs: []string{"sub_1001", "sub_1002"},
	},
})
if err != nil {
	return err
}
fmt.Println(res.ProcessID)
```

### CustomObjects.ListAssociatedRecords

Lista os registros de outros objetos associados a um ou mais registros de origem de um objeto personalizado.

**Quando usar:** Descobrir quais contatos ou outras entidades estão ligados a um item específico de um objeto personalizado.

**Rota da API:** `GET /objects/{object_type}/associated-records`

```go
func (s *CustomObjectsService) ListAssociatedRecords(ctx context.Context, objectType string, opts *CustomObjectListAssociatedRecordsOptions) (CustomObjectListAssociatedRecordsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `objectType` | `string` | Sim | Nome do tipo de objeto personalizado de origem usado na busca de associações. |
| `opts.ID` | `*int64` | Não | Identificador numérico interno da Brevo do registro de origem. |
| `opts.ExtID` | `string` | Não | Identificador externo do registro de origem no seu sistema. |
| `opts.Email` | `string` | Não | Endereço de e-mail do contato de origem (aceito apenas quando o tipo de objeto é "contact"). |
| `opts.SMS` | `string` | Não | Número de telefone com código do país do contato de origem (aceito apenas quando o tipo de objeto é "contact"). |
| `opts.IdentifierType` | `string` | Não | Tipo de identificador correspondente aos valores enviados em identifier. |
| `opts.Identifier` | `[]string` | Não | Lista de valores de identificadores de origem consultados em lote conforme o tipo definido em identifierType. |
| `opts.Type` | `[]string` | Não | Restringe a resposta apenas aos tipos de objetos associados informados na consulta. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de registros associados retornados por página. |
| `opts.Offset` | `*int64` | Não | Número de registros a pular no início da consulta para paginação. |

**Retorno:** `(CustomObjectListAssociatedRecordsResult, *Response, error)`. Devolve os registros associados encontrados, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `HasMore` | `bool` | Indica com true que existem mais registros associados disponíveis após esta página. |
| `Items` | `[]CustomObjectListAssociatedRecordsResultItem` | Registros associados desta página (até 20 por página, ou até o valor de limit quando identifier_type é usado). |
| `Offset` | `int64` | Deslocamento inicial (offset) que foi solicitado na consulta. |
| `Errors` | `[]CustomObjectListAssociatedResultErrorItem` | Lista de identificadores sem correspondência na ordem enviada (retornada sempre que identifier_type é usado). |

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
res, _, err := client.CustomObjects.ListAssociatedRecords(ctx, "assinaturas", &brevo.CustomObjectListAssociatedRecordsOptions{
	Email: "ana@example.com",
	Type:  []string{"contacts"},
})
if err != nil {
	return err
}
fmt.Println(len(res.Items), res.HasMore)
```

### CustomObjects.ListRecords

Lista os registros existentes de um objeto personalizado e o total de registros cadastrados para esse tipo.

**Quando usar:** Sincronizar ou paginar os itens cadastrados em uma entidade personalizada para exibir ou auditar no sistema interno.

**Rota da API:** `GET /objects/{object_type}/records`

```go
func (s *CustomObjectsService) ListRecords(ctx context.Context, objectType string, opts *CustomObjectListRecordsOptions) (CustomObjectListRecordsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `objectType` | `string` | Sim | Nome do tipo de objeto personalizado cujos registros serão listados. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de registros retornados por página. |
| `opts.PageNum` | `*int64` | Não | Número da página de resultados desejada na listagem paginada. |
| `opts.Sort` | `string` | Não | Ordem de classificação aplicada aos registros retornados. |
| `opts.Association` | `string` | Não | Define se e como as associações ligadas a cada registro devem ser incluídas na resposta. |

**Retorno:** `(CustomObjectListRecordsResult, *Response, error)`. Devolve a página de registros do objeto personalizado com a contagem total, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de registros existentes para este tipo de objeto. |
| `Records` | `[]CustomObjectListRecordsResultRecordItem` | Lista de registros do objeto personalizado retornados na página. |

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
res, _, err := client.CustomObjects.ListRecords(ctx, "assinaturas", &brevo.CustomObjectListRecordsOptions{
	Sort: "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Records))
```

### CustomObjects.UpsertBatch

Cria ou atualiza registros de um objeto personalizado em lote, incluindo seus atributos e associações com outros objetos.

**Quando usar:** Enviar de uma vez criações e atualizações de entidades próprias do negócio, como assinaturas ou matrículas.

**Rota da API:** `POST /objects/{object_type}/batch/upsert`

```go
func (s *CustomObjectsService) UpsertBatch(ctx context.Context, objectType string, req CustomObjectUpsertBatchParams) (CustomObjectUpsertBatchResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `objectType` | `string` | Sim | Nome do tipo de objeto personalizado no qual os registros serão criados ou atualizados. |
| `req.Records.Associations.ObjectType` | `string` | Sim | Nome do tipo de objeto personalizado de destino na associação. |
| `req.Records.Associations.Action` | `string` | Não | Ação aplicada à associação informada (como vincular ou desvincular registros). |
| `req.Records.Associations.Records.Identifiers.ExtID` | `string` | Não | Identificador externo do registro de destino que será associado ou desassociado. |
| `req.Records.Associations.Records.Identifiers.ID` | `*int64` | Não | Identificador interno da Brevo do registro de destino que será associado ou desassociado. |
| `req.Records.Attributes` | `map[string]any` | Não | Mapa com os atributos personalizados de cada registro enviado no lote. |
| `req.Records.Identifiers.ExtID` | `string` | Não | Identificador externo do registro principal no seu sistema, usado para criar ou localizar o cadastro. |
| `req.Records.Identifiers.ID` | `*int64` | Não | Identificador interno da Brevo do registro principal a atualizar. |

**Retorno:** `(CustomObjectUpsertBatchResult, *Response, error)`. Devolve o resultado do processamento em lote na Brevo, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem de confirmação ou orientação retornada pela API sobre o recebimento do lote. |
| `ProcessID` | `int64` | Identificador único do processo em segundo plano usado para acompanhar o andamento do lote. |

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
res, _, err := client.CustomObjects.UpsertBatch(ctx, "assinaturas", brevo.CustomObjectUpsertBatchParams{
	Records: []brevo.CustomObjectUpsertBatchParamsRecordItem{
		{
			Identifiers: &brevo.CustomObjectUpsertBatchRecordItemIdentifiers{ExtID: "sub_1001"},
			Attributes:  map[string]any{"plano": "pro", "status": "ativo"},
		},
	},
})
if err != nil {
	return err
}
fmt.Println(res.ProcessID)
```

