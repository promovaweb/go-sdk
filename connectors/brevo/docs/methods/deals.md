# Deals (Brevo SDK para Go)

Cria, consulta, atualiza, vincula e remove negócios (oportunidades) e funis no CRM da Brevo.

### Deals.Create

Cria um novo negócio (oportunidade de venda) no CRM da Brevo, podendo já vinculá-lo a empresas e contatos.

**Quando usar:** Abrir uma nova oportunidade comercial no CRM assim que um lead qualificado solicita proposta.

**Rota da API:** `POST /crm/deals`

```go
func (s *DealsService) Create(ctx context.Context, req CreateDealParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Attributes` | `map[string]any` | Não | Mapa com os atributos do negócio no CRM, como valor estimado, etapa do funil, responsável e data prevista. |
| `req.LinkedCompaniesIDs` | `[]string` | Não | Lista de identificadores das empresas do CRM que já nascem vinculadas a este negócio. |
| `req.LinkedContactsIDs` | `[]int64` | Não | Lista de identificadores numéricos dos contatos que já nascem vinculados a este negócio. |
| `req.Name` | `string` | Sim | Nome do negócio exibido no funil de vendas do CRM. |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador em texto do negócio criado, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único em formato de texto do recurso criado ou referenciado. |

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
res, _, err := client.Deals.Create(ctx, brevo.CreateDealParams{
	Name:              "Renovacao anual Acme",
	LinkedContactsIDs: []int64{101},
	Attributes:        map[string]any{"amount": 4500},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Deals.Delete

Exclui permanentemente um negócio do CRM da Brevo. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Remover do funil comercial uma oportunidade duplicada ou criada em teste.

**Rota da API:** `DELETE /crm/deals/{id}`

```go
func (s *DealsService) Delete(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único do negócio do CRM que será removido. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão do negócio e um eventual erro.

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
resp, err := client.Deals.Delete(ctx, "deal_55")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Deals.Get

Consulta os detalhes completos de um negócio específico do CRM, incluindo atributos e vínculos.

**Quando usar:** Carregar o estado atual, os valores e os contatos associados de uma oportunidade antes de atualizar a tela comercial.

**Rota da API:** `GET /crm/deals/{id}`

```go
func (s *DealsService) Get(ctx context.Context, id string) (Deal, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único do negócio do CRM que se deseja consultar. |

**Retorno:** `(Deal, *Response, error)`. Devolve os dados do negócio encontrado, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do negócio no CRM. |
| `Attributes` | `map[string]any` | Mapa com os atributos e valores registrados no negócio. |
| `LinkedContactsIDs` | `[]int64` | Lista de identificadores dos contatos vinculados a este negócio. |
| `LinkedCompaniesIDs` | `[]string` | Lista de identificadores das empresas vinculadas a este negócio. |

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
deal, _, err := client.Deals.Get(ctx, "deal_55")
if err != nil {
	return err
}
fmt.Println(deal.ID, len(deal.LinkedContactsIDs))
```

### Deals.GetPipeline

Consulta as etapas do funil de vendas padrão configurado no CRM da Brevo.

**Quando usar:** Descobrir os identificadores das etapas do funil principal antes de movimentar oportunidades via integração.

**Rota da API:** `GET /crm/pipeline/details`

```go
func (s *DealsService) GetPipeline(ctx context.Context) (Pipeline, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(Pipeline, *Response, error)`. Devolve os detalhes e etapas do funil de vendas, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pipeline` | `string` | Identificador único do funil de vendas. |
| `PipelineName` | `string` | Nome de exibição do funil de vendas no CRM. |
| `Stages` | `[]PipelineStageItem` | Lista ordenada das etapas que compõem este funil de vendas. |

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
pipe, _, err := client.Deals.GetPipeline(ctx)
if err != nil {
	return err
}
fmt.Println(pipe.PipelineName, len(pipe.Stages))
```

### Deals.GetPipelineByID

Consulta os detalhes e as etapas de um funil de vendas específico pelo seu identificador.

**Quando usar:** Mapear as etapas de um funil secundário, como pós-venda ou renovação, a partir do seu identificador.

**Rota da API:** `GET /crm/pipeline/details/{pipelineID}`

```go
func (s *DealsService) GetPipelineByID(ctx context.Context, pipelineID string) ([]Pipeline, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `pipelineID` | `string` | Sim | Identificador único do funil de vendas que se deseja consultar. |

**Retorno:** `([]Pipeline, *Response, error)`. Devolve a lista com os dados do funil de vendas consultado, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pipeline` | `string` | Identificador único do funil de vendas. |
| `PipelineName` | `string` | Nome de exibição do funil de vendas no CRM. |
| `Stages` | `[]PipelineStageItem` | Lista ordenada das etapas que compõem este funil de vendas. |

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
pipes, _, err := client.Deals.GetPipelineByID(ctx, "pipe_default")
if err != nil {
	return err
}
fmt.Println(len(pipes))
```

### Deals.Import

Envia um arquivo para importar negócios no CRM em segundo plano, criando novos registros ou atualizando existentes conforme o mapeamento de colunas.

**Quando usar:** Migrar uma carteira grande de oportunidades de outro CRM enviando uma planilha mapeada para processamento em lote.

**Rota da API:** `POST /crm/deals/import`

```go
func (s *DealsService) Import(ctx context.Context, file UploadFile, mapping map[string]any) (ProcessIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `file.Filename` | `string` | Não | Nome do arquivo enviado na requisição multipart para a Brevo. |
| `file.ContentType` | `string` | Não | Tipo MIME opcional do arquivo enviado (por exemplo, text/csv). |
| `file.Body` | `io.Reader` | Não | Fluxo de leitura com o conteúdo do arquivo de negócios que será enviado na importação. |
| `mapping` | `map[string]any` | Sim | Mapa que liga as colunas do arquivo importado aos campos e atributos de negócios no CRM. |

**Retorno:** `(ProcessIDResult, *Response, error)`. Devolve o identificador do processo de importação em segundo plano, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ProcessID` | `int64` | Identificador numérico do processo criado para acompanhar o andamento depois. |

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
file := brevo.UploadFile{
	Filename:    "negocios.csv",
	ContentType: "text/csv",
	Body:        strings.NewReader("name,amount\nPlano Pro,1200\n"),
}
res, _, err := client.Deals.Import(ctx, file, map[string]any{"deal_name": "name"})
if err != nil {
	return err
}
fmt.Println(res.ProcessID)
```

### Deals.LinkUnlink

Vincula ou desvincula contatos e empresas a um negócio existente no CRM.

**Quando usar:** Associar novos decisores ou empresas a uma negociação em andamento sem sobrescrever os demais campos do negócio.

**Rota da API:** `PATCH /crm/deals/link-unlink/{id}`

```go
func (s *DealsService) LinkUnlink(ctx context.Context, id string, req DealsLinkUnlinkParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único do negócio do CRM que terá seus vínculos alterados. |
| `req.LinkCompanyIDs` | `[]string` | Não | Lista de identificadores das empresas que serão vinculadas ao negócio. |
| `req.LinkContactIDs` | `[]int64` | Não | Lista de identificadores numéricos dos contatos que serão vinculados ao negócio. |
| `req.UnlinkCompanyIDs` | `[]string` | Não | Lista de identificadores das empresas que serão desvinculadas do negócio. |
| `req.UnlinkContactIDs` | `[]int64` | Não | Lista de identificadores numéricos dos contatos que serão desvinculados do negócio. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização dos vínculos e um eventual erro.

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
resp, err := client.Deals.LinkUnlink(ctx, "deal_55", brevo.DealsLinkUnlinkParams{
	LinkContactIDs: []int64{101},
	LinkCompanyIDs: []string{"comp_22"},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Deals.List

Lista os negócios cadastrados no CRM da Brevo, com filtros por nome, responsável, etapa, funil, data e vínculos.

**Quando usar:** Filtrar oportunidades por funil, etapa ou responsável para montar relatórios comerciais e sincronizações.

**Rota da API:** `GET /crm/deals`

```go
func (s *DealsService) List(ctx context.Context, opts *DealsListOptions) (DealsListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.FiltersAttributesDealName` | `string` | Não | Filtra os negócios pelo nome cadastrado no CRM. |
| `opts.FiltersAttributesDealOwner` | `string` | Não | Filtra os negócios pelo responsável atribuído no CRM. |
| `opts.FiltersAttributesDealStage` | `string` | Não | Filtra os negócios pela etapa atual no funil de vendas. |
| `opts.FiltersAttributesPipeline` | `string` | Não | Filtra os negócios pelo identificador do funil de vendas ao qual pertencem. |
| `opts.FiltersLinkedCompaniesIDs` | `string` | Não | Filtra os negócios vinculados aos identificadores de empresas informados. |
| `opts.FiltersLinkedContactsIDs` | `string` | Não | Filtra os negócios vinculados aos identificadores de contatos informados. |
| `opts.ModifiedSince` | `string` | Não | Filtra negócios modificados a partir da data e hora informadas. |
| `opts.CreatedSince` | `string` | Não | Retorna apenas negócios criados a partir da data e hora informadas. |
| `opts.Offset` | `*int64` | Não | Número de registros a pular no início da listagem para paginação. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de negócios retornados por página. |
| `opts.Sort` | `string` | Não | Direção da ordenação aplicada aos resultados. |
| `opts.SortBy` | `string` | Não | Campo usado para definir a ordenação dos negócios na resposta. |

**Retorno:** `(DealsListResult, *Response, error)`. Devolve a lista de negócios encontrados, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]Deal` | Lista de negócios retornados pela API. |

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
res, _, err := client.Deals.List(ctx, &brevo.DealsListOptions{
	FiltersAttributesPipeline: "pipe_default",
	Sort:                      "desc",
})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Deals.ListAttributes

Lista todos os atributos configurados para negócios no CRM da Brevo.

**Quando usar:** Conferir quais campos personalizados existem para negócios antes de montar um formulário ou carga de dados.

**Rota da API:** `GET /crm/attributes/deals`

```go
func (s *DealsService) ListAttributes(ctx context.Context) ([]CRMAttribute, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `([]CRMAttribute, *Response, error)`. Devolve a lista de atributos de negócios disponíveis no CRM, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `InternalName` | `string` | Nome interno do atributo usado nas chamadas de API. |
| `AttributeTypeName` | `string` | Tipo de dado aceito pelo atributo no CRM. |
| `Label` | `string` | Rótulo legível exibido para o atributo na interface do CRM. |
| `AttributeOptions` | `[]KeyValue` | Opções disponíveis quando o atributo é de seleção única ou múltipla escolha. |
| `IsRequired` | `bool` | Indica se o preenchimento deste atributo é obrigatório. |
| `IsValueReadonly` | `bool` | Indica se o valor deste atributo é somente leitura. |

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
attrs, _, err := client.Deals.ListAttributes(ctx)
if err != nil {
	return err
}
fmt.Println(len(attrs))
```

### Deals.ListPipelines

Lista todos os funis de vendas cadastrados no CRM da Brevo, com suas respectivas etapas.

**Quando usar:** Listar todos os funis comerciais disponíveis na conta para que o usuário escolha em qual deseja operar.

**Rota da API:** `GET /crm/pipeline/details/all`

```go
func (s *DealsService) ListPipelines(ctx context.Context) ([]Pipeline, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `([]Pipeline, *Response, error)`. Devolve a lista completa de funis de vendas da conta, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pipeline` | `string` | Identificador único do funil de vendas. |
| `PipelineName` | `string` | Nome de exibição do funil de vendas no CRM. |
| `Stages` | `[]PipelineStageItem` | Lista ordenada das etapas que compõem este funil de vendas. |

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
pipes, _, err := client.Deals.ListPipelines(ctx)
if err != nil {
	return err
}
fmt.Println(len(pipes))
```

### Deals.Update

Atualiza o nome, os atributos ou os vínculos de empresas e contatos de um negócio existente no CRM.

**Quando usar:** Avançar a etapa, revisar o valor estimado ou renomear uma oportunidade conforme a negociação evolui.

**Rota da API:** `PATCH /crm/deals/{id}`

```go
func (s *DealsService) Update(ctx context.Context, id string, req UpdateDealParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único do negócio do CRM que será atualizado. |
| `req.Attributes` | `map[string]any` | Não | Mapa com os atributos do negócio que terão seus valores alterados. |
| `req.LinkedCompaniesIDs` | `[]string` | Não | Lista atualizada de identificadores de empresas vinculadas ao negócio. |
| `req.LinkedContactsIDs` | `[]int64` | Não | Lista atualizada de identificadores numéricos de contatos vinculados ao negócio. |
| `req.Name` | `string` | Não | Novo nome do negócio exibido no CRM. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização do negócio e um eventual erro.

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
resp, err := client.Deals.Update(ctx, "deal_55", brevo.UpdateDealParams{
	Name:       "Renovacao anual Acme Q2",
	Attributes: map[string]any{"amount": 5200},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

