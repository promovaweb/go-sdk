# SMSCampaigns (Brevo SDK para Go)

Cria, edita, testa, envia e acompanha campanhas de SMS marketing.

### SMSCampaigns.Create

Cria uma nova campanha de SMS com texto, remetente, listas de destinatários e agendamento opcional. Se você informar uma data de agendamento, a campanha será enviada aos clientes naquele horário e consumirá créditos de SMS.

**Quando usar:** Para preparar uma nova campanha promocional ou informativa por SMS com listas de destino e horário programado de envio.

**Rota da API:** `POST /smsCampaigns`

```go
func (s *SMSCampaignsService) Create(ctx context.Context, req SMSCampaignCreateParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Content` | `string` | Sim | Texto da mensagem de SMS que os destinatários vão receber. |
| `req.Name` | `string` | Sim | Nome interno da campanha para organização no painel da Brevo. |
| `req.OrganisationPrefix` | `string` | Não | Prefixo curto com o nome da sua empresa para o destinatário reconhecer quem enviou o SMS. |
| `req.Recipients.ExclusionListIDs` | `[]int64` | Não | Identificadores das listas de contatos que não devem receber esta campanha. |
| `req.Recipients.ListIDs` | `[]int64` | Sim | Identificadores das listas de contatos que vão receber a campanha. |
| `req.ScheduledAt` | `string` | Não | Data e hora em UTC (formato YYYY-MM-DDTHH:mm:ss.SSSZ) programadas para o disparo automático da campanha. |
| `req.Sender` | `string` | Sim | Nome ou identificador do remetente exibido no celular do destinatário. |
| `req.UnicodeEnabled` | `*bool` | Não | Ativa o suporte a caracteres especiais e acentos (Unicode) no texto do SMS. |
| `req.UnsubscribeInstruction` | `string` | Não | Texto com a instrução para o destinatário cancelar o recebimento de futuros SMS. |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador da campanha criada (IDResult), a resposta HTTP e um erro se a operação falhar.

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
unicode := true
out, _, err := client.SMSCampaigns.Create(ctx, brevo.SMSCampaignCreateParams{
	Name:           "Aviso de liquidação de inverno",
	Sender:         "LojaExemplo",
	Content:        "Ofertas válidas até domingo em https://app.example.com/ofertas",
	UnicodeEnabled: &unicode,
	Recipients: &brevo.SMSCampaignCreateParamsRecipients{
		ListIDs: []int64{10, 11},
	},
})
if err != nil {
	return err
}
fmt.Println(out.ID)
```

### SMSCampaigns.Delete

Exclui permanentemente uma campanha de SMS da conta. Esta ação não pode ser desfeita.

**Quando usar:** Para limpar rascunhos descartados ou campanhas de SMS antigas que não precisam mais permanecer na conta.

**Rota da API:** `DELETE /smsCampaigns/{campaignId}`

```go
func (s *SMSCampaignsService) Delete(ctx context.Context, campaignID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de SMS que será excluída. |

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
resp, err := client.SMSCampaigns.Delete(ctx, 501)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### SMSCampaigns.ExportRecipients

Solicita a exportação em segundo plano dos destinatários de uma campanha de SMS, filtrados conforme a interação com a mensagem.

**Quando usar:** Após um disparo de SMS, para gerar um arquivo com quem recebeu, clicou ou descadastrou e analisar o resultado fora da plataforma.

**Rota da API:** `POST /smsCampaigns/{campaignId}/exportRecipients`

```go
func (s *SMSCampaignsService) ExportRecipients(ctx context.Context, campaignID int64, req SMSCampaignExportRecipientsParams) (ProcessIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de SMS cujos destinatários serão exportados. |
| `req.NotifyURL` | `string` | Não | Endereço (URL) do seu sistema que será chamado pela Brevo quando a exportação terminar. |
| `req.RecipientsType` | `string` | Sim | Filtro que define qual grupo de destinatários exportar conforme a interação na campanha (por exemplo, todos, entregues ou com falha). |

**Retorno:** `(ProcessIDResult, *Response, error)`. Devolve o identificador do processo assíncrono de exportação (ProcessIDResult), a resposta HTTP e um erro se a operação falhar.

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
out, _, err := client.SMSCampaigns.ExportRecipients(ctx, 501, brevo.SMSCampaignExportRecipientsParams{
	RecipientsType: "answered",
	NotifyURL:      "https://app.example.com/webhook/exportacao-sms",
})
if err != nil {
	return err
}
fmt.Println(out)
```

### SMSCampaigns.Get

Consulta os detalhes e estatísticas de uma campanha de SMS específica.

**Quando usar:** Para conferir o texto configurado, as listas associadas e os indicadores de entrega de uma campanha de SMS específica.

**Rota da API:** `GET /smsCampaigns/{campaignId}`

```go
func (s *SMSCampaignsService) Get(ctx context.Context, campaignID int64) (SMSCampaignGetResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de SMS que você deseja consultar. |

**Retorno:** `(SMSCampaignGetResult, *Response, error)`. Devolve os dados completos da campanha de SMS (SMSCampaignGetResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Content` | `string` | Texto da mensagem enviada pela campanha de SMS. |
| `CreatedAt` | `string` | Data e hora em UTC em que a campanha de SMS foi criada (formato ISO 8601). |
| `ID` | `int64` | Identificador numérico único da campanha de SMS. |
| `ModifiedAt` | `string` | Data e hora em UTC da última alteração feita na campanha de SMS (formato ISO 8601). |
| `Name` | `string` | Nome interno da campanha de SMS. |
| `OrganisationPrefix` | `string` | Prefixo da marca adicionado antes do conteúdo da mensagem para identificação. |
| `ScheduledAt` | `string` | Data e hora em UTC agendadas para o envio da campanha de SMS. |
| `Sender` | `string` | Nome ou identificador do remetente configurado na campanha de SMS. |
| `SentDate` | `string` | Data e hora em UTC em que a campanha de SMS foi enviada (formato ISO 8601). |
| `Status` | `string` | Situação atual da campanha de SMS (como rascunho, agendada ou enviada). |
| `UnsubscribeInstruction` | `string` | Instruções exibidas para o destinatário cancelar futuros envios de SMS. |
| `Recipients` | `SMSCampaignGetResultRecipients` | Listas incluídas e excluídas como destinatários da campanha de SMS. |
| `Statistics` | `SMSCampaignListResultCampaignItemStatistics` | Métricas de envio, entrega e respostas da campanha de SMS. |
| `Tags` | `[]string` | Etiquetas associadas à campanha de SMS para organização. |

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
campaign, _, err := client.SMSCampaigns.Get(ctx, 501)
if err != nil {
	return err
}
fmt.Println(campaign)
```

### SMSCampaigns.List

Lista as campanhas de SMS criadas na conta, podendo filtrar pelo estado atual da campanha.

**Quando usar:** Para listar campanhas de SMS por período ou estado e montar um calendário ou relatório de envios.

**Rota da API:** `GET /smsCampaigns`

```go
func (s *SMSCampaignsService) List(ctx context.Context, opts *SMSCampaignListOptions) (SMSCampaignListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Status` | `string` | Não | Filtra as campanhas pelo estado em que se encontram (por exemplo, rascunho, agendada ou enviada). |
| `opts.StartDate` | `string` | Não | Data inicial do período usado para filtrar as campanhas retornadas. |
| `opts.EndDate` | `string` | Não | Data final do período usado para filtrar as campanhas retornadas. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de campanhas de SMS retornadas por página da consulta. |
| `opts.Offset` | `*int64` | Não | Índice inicial da paginação para pular campanhas já consultadas. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos resultados retornados pela consulta. |

**Retorno:** `(SMSCampaignListResult, *Response, error)`. Devolve a lista de campanhas de SMS (SMSCampaignListResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Campaigns` | `[]SMSCampaignListResultCampaignItem` | Lista com os dados resumidos de cada campanha de SMS encontrada. |
| `Count` | `int64` | Quantidade total de campanhas de SMS retornadas pela consulta. |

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
out, _, err := client.SMSCampaigns.List(ctx, &brevo.SMSCampaignListOptions{
	Status: "sent",
	Limit:  &limit,
	Sort:   "desc",
})
if err != nil {
	return err
}
fmt.Println(out)
```

### SMSCampaigns.SendNow

Dispara imediatamente uma campanha de SMS para todos os destinatários configurados. Esta operação envia mensagens reais aos clientes finais, consome créditos de SMS e não pode ser desfeita após o início do envio.

**Quando usar:** Quando a campanha de SMS já foi revisada e aprovada e precisa sair imediatamente, sem aguardar agendamento.

**Rota da API:** `POST /smsCampaigns/{campaignId}/sendNow`

```go
func (s *SMSCampaignsService) SendNow(ctx context.Context, campaignID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de SMS que será enviada agora. |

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
resp, err := client.SMSCampaigns.SendNow(ctx, 501)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### SMSCampaigns.SendReport

Envia por e-mail o relatório de desempenho de uma campanha de SMS para os destinatários informados. Esta operação dispara um e-mail real com o resumo da campanha.

**Quando usar:** Para encaminhar automaticamente o resumo de entregas e cliques de uma campanha de SMS para a equipe ou para um cliente.

**Rota da API:** `POST /smsCampaigns/{campaignId}/sendReport`

```go
func (s *SMSCampaignsService) SendReport(ctx context.Context, campaignID int64, req SendReportParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de SMS cujo relatório será enviado. |
| `req.Email.Body` | `string` | Sim | Texto personalizado que acompanha o e-mail do relatório. |
| `req.Email.To` | `[]string` | Sim | Lista de endereços de e-mail que vão receber o relatório da campanha. |
| `req.Language` | `string` | Não | Idioma usado no texto do relatório enviado por e-mail. |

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
resp, err := client.SMSCampaigns.SendReport(ctx, 501, brevo.SendReportParams{
	Language: "pt",
	Email: brevo.SendReportParamsEmail{
		To:   []string{"ana@example.com"},
		Body: "Segue o relatório consolidado da campanha de SMS.",
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### SMSCampaigns.SendTest

Envia uma mensagem de teste de uma campanha de SMS para um número de celular específico para conferência antes do disparo oficial. Esta operação envia um SMS real ao número informado e consome créditos de SMS.

**Quando usar:** Antes do envio para toda a base, para conferir no celular como o texto, os acentos e o link aparecem na prática.

**Rota da API:** `POST /smsCampaigns/{campaignId}/sendTest`

```go
func (s *SMSCampaignsService) SendTest(ctx context.Context, campaignID int64, req SMSCampaignSendTestParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de SMS que será testada. |
| `req.PhoneNumber` | `string` | Não | Número de celular (com código do país) que vai receber o SMS de teste. |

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
resp, err := client.SMSCampaigns.SendTest(ctx, 501, brevo.SMSCampaignSendTestParams{
	PhoneNumber: "+15550100",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### SMSCampaigns.Update

Atualiza as configurações de uma campanha de SMS existente, como texto, remetente, listas de destinatários e agendamento.

**Quando usar:** Para revisar texto, remetente, listas ou data agendada de uma campanha de SMS antes que ela seja disparada.

**Rota da API:** `PUT /smsCampaigns/{campaignId}`

```go
func (s *SMSCampaignsService) Update(ctx context.Context, campaignID int64, req SMSCampaignUpdateParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de SMS que será alterada. |
| `req.Content` | `string` | Não | Novo texto da mensagem de SMS da campanha. |
| `req.Name` | `string` | Não | Novo nome interno da campanha no painel. |
| `req.OrganisationPrefix` | `string` | Não | Novo prefixo identificando a empresa no início da mensagem. |
| `req.Recipients.ExclusionListIDs` | `[]int64` | Não | Identificadores das listas de contatos que devem ficar de fora do envio. |
| `req.Recipients.ListIDs` | `[]int64` | Sim | Identificadores das listas de contatos que devem receber a campanha. |
| `req.ScheduledAt` | `string` | Não | Nova data e hora em UTC (formato YYYY-MM-DDTHH:mm:ss.SSSZ) para o envio automático. |
| `req.Sender` | `string` | Não | Novo nome ou identificador do remetente exibido no celular do destinatário. |
| `req.UnicodeEnabled` | `*bool` | Não | Indica se a mensagem deve usar codificação Unicode para acentos e símbolos especiais. |
| `req.UnsubscribeInstruction` | `string` | Não | Novo texto com a instrução de descadastramento exibida ao destinatário. |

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
resp, err := client.SMSCampaigns.Update(ctx, 501, brevo.SMSCampaignUpdateParams{
	Name:    "Aviso de liquidação de inverno v2",
	Content: "Último dia de ofertas em https://app.example.com/ofertas",
	Sender:  "LojaExemplo",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### SMSCampaigns.UpdateStatus

Altera o estado de uma campanha de SMS, como pausar, retomar ou arquivar o envio.

**Quando usar:** Para suspender uma campanha agendada, retomar um envio pausado ou arquivar uma ação já encerrada.

**Rota da API:** `PUT /smsCampaigns/{campaignId}/status`

```go
func (s *SMSCampaignsService) UpdateStatus(ctx context.Context, campaignID int64, req UpdateCampaignStatusParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `campaignID` | `int64` | Sim | Identificador numérico da campanha de SMS que terá o estado alterado. |
| `req.Status` | `string` | Não | Novo estado a ser aplicado à campanha. |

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
resp, err := client.SMSCampaigns.UpdateStatus(ctx, 501, brevo.UpdateCampaignStatusParams{
	Status: "suspended",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

