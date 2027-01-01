# WhatsAppCampaigns (Brevo SDK para Go)

Cria, gerencia e acompanha campanhas e modelos aprovados de mensagens no WhatsApp.

### WhatsAppCampaigns.Create

Cria e agenda (ou dispara) uma campanha de WhatsApp usando um modelo aprovado para os segmentos e listas selecionados. Esta operação envia mensagens reais aos clientes finais e consome créditos de WhatsApp.

**Quando usar:** Para programar ou iniciar uma campanha em massa no WhatsApp usando um modelo já aprovado para listas específicas.

**Rota da API:** `POST /whatsappCampaigns`

```go
func (s *WhatsAppCampaignsService) Create(ctx context.Context, req WhatsAppCampaignCreateParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Name` | `string` | Sim | Nome interno da campanha de WhatsApp no painel da Brevo. |
| `req.Recipients.ExcludedListIDs` | `[]int64` | Não | Identificadores das listas de contatos excluídas deste disparo. |
| `req.Recipients.ListIDs` | `[]int64` | Não | Identificadores das listas de contatos que vão receber a campanha. |
| `req.Recipients.Segments` | `[]int64` | Não | Identificadores dos segmentos de contatos incluídos na campanha. |
| `req.ScheduledAt` | `string` | Sim | Data e hora em UTC (formato YYYY-MM-DDTHH:mm:ss.SSSZ) programadas para o disparo da campanha. |
| `req.TemplateID` | `int64` | Sim | Identificador numérico do modelo de WhatsApp já aprovado que será enviado. |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador da campanha de WhatsApp criada (IDResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico atribuído pela Brevo ao recurso recém-criado. |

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
res, _, err := client.WhatsAppCampaigns.Create(ctx, brevo.WhatsAppCampaignCreateParams{
	Name:        "Lancamento Maio",
	TemplateID:  15,
	ScheduledAt: "2026-06-15T12:00:00Z",
	Recipients: brevo.WhatsAppCampaignCreateParamsRecipients{
		ListIDs: []int64{10, 12},
	},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### WhatsAppCampaigns.CreateTemplate

Cria um novo modelo (template) de mensagem para campanhas de WhatsApp, com texto, idioma, categoria e mídia opcional no cabeçalho.

**Quando usar:** Ao preparar uma nova mensagem padronizada de WhatsApp para posterior aprovação e uso em campanhas.

**Rota da API:** `POST /whatsappCampaigns/template`

```go
func (s *WhatsAppCampaignsService) CreateTemplate(ctx context.Context, req WhatsAppCampaignCreateTemplateParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.BodyText` | `string` | Sim | Texto principal da mensagem que o cliente vai ler no WhatsApp. |
| `req.Category` | `string` | Sim | Categoria do modelo exigida pela plataforma do WhatsApp (como marketing ou utilidade). |
| `req.HeaderText` | `string` | Não | Texto opcional exibido no cabeçalho da mensagem. |
| `req.Language` | `string` | Sim | Código do idioma em que o modelo foi escrito. |
| `req.MediaURL` | `string` | Não | Endereço público (URL) da mídia exibida no cabeçalho do modelo (não aceita arquivo local). |
| `req.Name` | `string` | Sim | Nome identificador do modelo de WhatsApp. |
| `req.Source` | `string` | Não | Origem do modelo na plataforma (por exemplo, criado na conta ou em automação). |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador do modelo de WhatsApp criado (IDResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico atribuído pela Brevo ao recurso recém-criado. |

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
res, _, err := client.WhatsAppCampaigns.CreateTemplate(ctx, brevo.WhatsAppCampaignCreateTemplateParams{
	Name:       "aviso_novidades",
	Language:   "pt_BR",
	Category:   "MARKETING",
	HeaderText: "Novidades da semana",
	BodyText:   "Confira as ofertas disponiveis para voce hoje.",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### WhatsAppCampaigns.Delete

Exclui permanentemente uma campanha de WhatsApp da conta. Esta ação não pode ser desfeita.

**Quando usar:** Para excluir uma campanha de WhatsApp em rascunho ou antiga que não precisa permanecer na conta.

**Rota da API:** `DELETE /whatsappCampaigns/{campaignId}`

```go
func (s *WhatsAppCampaignsService) Delete(ctx context.Context, campaignID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de WhatsApp que será excluída. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.WhatsAppCampaigns.Delete(ctx, 88)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### WhatsAppCampaigns.Get

Consulta os detalhes e resultados de uma campanha de WhatsApp específica.

**Quando usar:** Para acompanhar o status, o agendamento e as métricas de entrega de uma campanha de WhatsApp específica.

**Rota da API:** `GET /whatsappCampaigns/{campaignId}`

```go
func (s *WhatsAppCampaignsService) Get(ctx context.Context, campaignID int64) (WhatsAppCampaignGetResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de WhatsApp que será consultada. |

**Retorno:** `(WhatsAppCampaignGetResult, *Response, error)`. Devolve os dados completos da campanha de WhatsApp (WhatsAppCampaignGetResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CampaignName` | `string` | Nome identificador da campanha de WhatsApp. |
| `CampaignStatus` | `string` | Situação atual da campanha de WhatsApp. |
| `CreatedAt` | `string` | Data e hora em UTC em que a campanha foi criada. |
| `ID` | `int64` | Identificador numérico único da campanha de WhatsApp. |
| `ModifiedAt` | `string` | Data e hora em UTC da última alteração registrada na campanha. |
| `ScheduledAt` | `string` | Data e hora em UTC agendadas para o envio da campanha. |
| `Recipients` | `WhatsAppCampaignGetResultRecipients` | Listas e segmentos definidos como destinatários da campanha. |
| `SenderNumber` | `string` | Número de WhatsApp usado como remetente da campanha. |
| `Stats` | `*WhatsAppCampStats` | Resumo estatístico de envios, entregas, leituras e descadastros da campanha. |
| `Template` | `WhatsAppCampaignGetResultTemplate` | Detalhes completos do modelo de WhatsApp utilizado nesta campanha. |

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
camp, _, err := client.WhatsAppCampaigns.Get(ctx, 88)
if err != nil {
	return err
}
fmt.Println(camp.CampaignName, camp.CampaignStatus)
```

### WhatsAppCampaigns.GetConfig

Consulta as informações de configuração da sua conta de WhatsApp Business integrada à Brevo.

**Quando usar:** Antes de disparar campanhas, para conferir a qualidade do número, o status da conta comercial e o limite diário de envio.

**Rota da API:** `GET /whatsappCampaigns/config`

```go
func (s *WhatsAppCampaignsService) GetConfig(ctx context.Context) (WhatsAppCampaignGetConfigResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(WhatsAppCampaignGetConfigResult, *Response, error)`. Devolve os dados da conta de WhatsApp configurada (WhatsAppCampaignGetConfigResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BusinessStatus` | `string` | Situação de verificação da conta comercial do WhatsApp Business. |
| `PhoneNumberNameStatus` | `string` | Situação de aprovação do nome de exibição vinculado ao número de WhatsApp. |
| `PhoneNumberQuality` | `string` | Indicador de qualidade do número de telefone associado à conta de WhatsApp. |
| `SendingLimit` | `string` | Faixa atual de limite de envio permitida para a conta de WhatsApp. |
| `WhatsAppBusinessAccountID` | `string` | Identificador único da conta do WhatsApp Business. |
| `WhatsAppBusinessAccountStatus` | `string` | Situação operacional geral da conta de WhatsApp API. |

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
cfg, _, err := client.WhatsAppCampaigns.GetConfig(ctx)
if err != nil {
	return err
}
fmt.Println(cfg.BusinessStatus, cfg.SendingLimit)
```

### WhatsAppCampaigns.List

Lista todas as campanhas de WhatsApp criadas na conta.

**Quando usar:** Ao listar o histórico de campanhas de WhatsApp da conta para relatórios ou painel administrativo.

**Rota da API:** `GET /whatsappCampaigns`

```go
func (s *WhatsAppCampaignsService) List(ctx context.Context, opts *WhatsAppCampaignListOptions) (WhatsAppCampaignListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.StartDate` | `string` | Não | Data inicial do período usado para filtrar as campanhas retornadas. |
| `opts.EndDate` | `string` | Não | Data final do período usado para filtrar as campanhas retornadas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de campanhas de WhatsApp retornadas por página. |
| `opts.Offset` | `*int64` | Não | Índice inicial da paginação para percorrer os resultados. |
| `opts.Sort` | `string` | Não | Ordem de classificação aplicada às campanhas retornadas. |

**Retorno:** `(WhatsAppCampaignListResult, *Response, error)`. Devolve a lista de campanhas de WhatsApp (WhatsAppCampaignListResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Campaigns` | `[]WhatsAppCampaignListResultCampaignItem` | Lista com os dados resumidos de cada campanha de WhatsApp. |
| `Count` | `int64` | Quantidade total de campanhas de WhatsApp retornadas pela consulta. |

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
res, _, err := client.WhatsAppCampaigns.List(ctx, &brevo.WhatsAppCampaignListOptions{
	Limit: &limit,
	Sort:  "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count)
```

### WhatsAppCampaigns.ListTemplates

Lista os modelos (templates) de WhatsApp cadastrados na conta, podendo filtrar pela origem do modelo.

**Quando usar:** Para localizar os modelos de WhatsApp aprovados e disponíveis antes de montar uma nova campanha.

**Rota da API:** `GET /whatsappCampaigns/template-list`

```go
func (s *WhatsAppCampaignsService) ListTemplates(ctx context.Context, opts *WhatsAppCampaignListTemplatesOptions) (WhatsAppCampaignListTemplatesResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.StartDate` | `string` | Não | Data inicial do período usado para filtrar os modelos retornados. |
| `opts.EndDate` | `string` | Não | Data final do período usado para filtrar os modelos retornados. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de modelos retornados por página. |
| `opts.Offset` | `*int64` | Não | Índice inicial da paginação para percorrer a listagem. |
| `opts.Sort` | `string` | Não | Ordem de classificação aplicada aos modelos listados. |
| `opts.Source` | `string` | Não | Filtra os modelos conforme a origem em que foram criados. |

**Retorno:** `(WhatsAppCampaignListTemplatesResult, *Response, error)`. Devolve a lista de modelos de WhatsApp encontrados (WhatsAppCampaignListTemplatesResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de modelos de WhatsApp retornados pela consulta. |
| `Templates` | `[]WhatsAppCampaignListResultTemplateItem` | Lista com os dados de cada modelo de WhatsApp encontrado. |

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
res, _, err := client.WhatsAppCampaigns.ListTemplates(ctx, &brevo.WhatsAppCampaignListTemplatesOptions{
	Limit: &limit,
	Sort:  "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count)
```

### WhatsAppCampaigns.SubmitTemplateApproval

Envia um modelo de WhatsApp já criado para revisão e aprovação antes que ele possa ser usado em campanhas reais.

**Quando usar:** Logo após criar um modelo de WhatsApp, para submetê-lo à revisão obrigatória antes de poder usá-lo em envios.

**Rota da API:** `POST /whatsappCampaigns/template/approval/{templateId}`

```go
func (s *WhatsAppCampaignsService) SubmitTemplateApproval(ctx context.Context, templateID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `templateID` | `int64` | Sim | Identificador numérico do modelo de WhatsApp que será submetido à aprovação. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.WhatsAppCampaigns.SubmitTemplateApproval(ctx, 15)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### WhatsAppCampaigns.Update

Atualiza uma campanha de WhatsApp existente, permitindo alterar nome, status, público-alvo ou reagendar o horário de envio.

**Quando usar:** Para renomear, pausar, alterar destinatários ou reagendar uma campanha de WhatsApp antes do disparo.

**Rota da API:** `PUT /whatsappCampaigns/{campaignId}`

```go
func (s *WhatsAppCampaignsService) Update(ctx context.Context, campaignID int64, req WhatsAppCampaignUpdateParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de WhatsApp que será alterada. |
| `req.CampaignName` | `string` | Não | Novo nome interno da campanha. |
| `req.CampaignStatus` | `string` | Não | Novo estado aplicado à campanha. |
| `req.Recipients.ExcludedListIDs` | `[]int64` | Não | Lista atualizada de identificadores de listas excluídas do envio. |
| `req.Recipients.ListIDs` | `[]int64` | Não | Lista atualizada de identificadores de listas incluídas no envio. |
| `req.Recipients.Segments` | `[]int64` | Não | Lista atualizada de identificadores de segmentos incluídos no envio. |
| `req.RescheduleFor` | `string` | Não | Nova data e hora em UTC (formato YYYY-MM-DDTHH:mm:ss.SSSZ) para reagendar o disparo da campanha. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo e um erro se a operação falhar.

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
resp, err := client.WhatsAppCampaigns.Update(ctx, 88, brevo.WhatsAppCampaignUpdateParams{
	CampaignName:  "Lancamento Maio Revisado",
	RescheduleFor: "2026-06-16T12:00:00Z",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

