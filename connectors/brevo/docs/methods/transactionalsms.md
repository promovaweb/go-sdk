# TransactionalSMS (Brevo SDK para Go)

Envia mensagens SMS transacionais e consulta relatórios, eventos e bloqueios de entrega.

### TransactionalSMS.GetAggregatedReport

Retorna o resumo consolidado das métricas de SMS transacional em um período (envios, entregas e falhas).

**Quando usar:** Para consultar o total consolidado de SMS enviados, entregues e rejeitados em uma janela de dias.

**Rota da API:** `GET /transactionalSMS/statistics/aggregatedReport`

```go
func (s *TransactionalSMSService) GetAggregatedReport(ctx context.Context, opts *SMSGetAggregatedReportOptions) (SMSGetAggregatedReportResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.StartDate` | `string` | Não | Data inicial do intervalo considerado no relatório consolidado. |
| `opts.EndDate` | `string` | Não | Data final do intervalo considerado no relatório consolidado. |
| `opts.Days` | `*int64` | Não | Quantidade de dias recentes, incluindo hoje, considerada no cálculo do relatório. |
| `opts.Tag` | `string` | Não | Filtra as estatísticas apenas para SMS enviados com uma etiqueta específica. |

**Retorno:** `(SMSGetAggregatedReportResult, *Response, error)`. Devolve o relatório agregado de SMS (SMSGetAggregatedReportResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Accepted` | `int64` | Quantidade de mensagens SMS aceitas para envio no período. |
| `Blocked` | `int64` | Quantidade de envios bloqueados por restrição de contato no período. |
| `Delivered` | `int64` | Quantidade de mensagens SMS entregues com sucesso no período. |
| `HardBounces` | `int64` | Quantidade de falhas permanentes de entrega no período. |
| `Range` | `string` | Intervalo de datas coberto pelo relatório consolidado. |
| `Rejected` | `int64` | Quantidade de mensagens SMS rejeitadas no período. |
| `Replied` | `int64` | Quantidade de respostas recebidas aos SMS enviados no período. |
| `Requests` | `int64` | Quantidade total de solicitações de envio de SMS registradas no período. |
| `Skipped` | `int64` | Quantidade de mensagens SMS ignoradas no período. |
| `SoftBounces` | `int64` | Quantidade de falhas temporárias de entrega no período. |
| `Unsubscribed` | `int64` | Quantidade de descadastros registrados no período. |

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
days := int64(7)
report, _, err := client.TransactionalSMS.GetAggregatedReport(ctx, &brevo.SMSGetAggregatedReportOptions{
	Days: &days,
	Tag:  "otp",
})
if err != nil {
	return err
}
fmt.Println(report.Requests, report.Delivered)
```

### TransactionalSMS.ListEvents

Lista eventos individuais (não agregados) de SMS transacionais, como envios, entregas e rejeições.

**Quando usar:** Ao diagnosticar falhas de entrega ou confirmar o recebimento de SMS individuais para um número específico.

**Rota da API:** `GET /transactionalSMS/statistics/events`

```go
func (s *TransactionalSMSService) ListEvents(ctx context.Context, opts *SMSListEventsOptions) (SMSListEventsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de eventos retornados por página. |
| `opts.StartDate` | `string` | Não | Data inicial do período de busca dos eventos de SMS. |
| `opts.EndDate` | `string` | Não | Data final do período de busca dos eventos de SMS. |
| `opts.Offset` | `*int64` | Não | Índice inicial da paginação para avançar nos resultados. |
| `opts.Days` | `*int64` | Não | Quantidade de dias recentes, incluindo hoje, para buscar os eventos. |
| `opts.PhoneNumber` | `string` | Não | Filtra os eventos para um número de celular específico. |
| `opts.Event` | `string` | Não | Filtra pelo tipo de evento de entrega desejado. |
| `opts.Tags` | `string` | Não | Filtra os eventos pelas etiquetas usadas nos envios de SMS. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos eventos retornados. |

**Retorno:** `(SMSListEventsResult, *Response, error)`. Devolve a lista de eventos de SMS encontrados (SMSListEventsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Events` | `[]SMSListEventsResultEventItem` | Lista cronológica de eventos registrados para os SMS transacionais. |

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
limit := int64(25)
res, _, err := client.TransactionalSMS.ListEvents(ctx, &brevo.SMSListEventsOptions{
	PhoneNumber: "+15550100",
	Event:       "delivered",
	Limit:       &limit,
})
if err != nil {
	return err
}
fmt.Println(len(res.Events))
```

### TransactionalSMS.ListReports

Retorna as estatísticas de SMS transacional agrupadas dia a dia dentro de um período.

**Quando usar:** Para acompanhar o desempenho diário dos envios de SMS transacional e identificar picos de rejeição.

**Rota da API:** `GET /transactionalSMS/statistics/reports`

```go
func (s *TransactionalSMSService) ListReports(ctx context.Context, opts *SMSListReportsOptions) (SMSListReportsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.StartDate` | `string` | Não | Data inicial do intervalo de relatórios diários. |
| `opts.EndDate` | `string` | Não | Data final do intervalo de relatórios diários. |
| `opts.Days` | `*int64` | Não | Quantidade de dias recentes, incluindo hoje, considerada no relatório diário. |
| `opts.Tag` | `string` | Não | Filtra os relatórios diários apenas para SMS com uma etiqueta específica. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos registros diários retornados. |

**Retorno:** `(SMSListReportsResult, *Response, error)`. Devolve a série diária de relatórios de SMS (SMSListReportsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Reports` | `[]SMSListReportsResultReportItem` | Lista com os indicadores consolidados de cada dia do período consultado. |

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
res, _, err := client.TransactionalSMS.ListReports(ctx, &brevo.SMSListReportsOptions{
	StartDate: "2026-05-01",
	EndDate:   "2026-05-07",
	Tag:       "otp",
})
if err != nil {
	return err
}
fmt.Println(len(res.Reports))
```

### TransactionalSMS.Send

Envia uma mensagem de SMS transacional de forma assíncrona para um número de celular. Esta operação envia um SMS real ao cliente final, consome créditos de SMS e nunca é reenviada automaticamente após falha.

**Quando usar:** Para disparar códigos de verificação, alertas de entrega ou avisos rápidos por SMS em modo assíncrono.

**Rota da API:** `POST /transactionalSMS/send`

```go
func (s *TransactionalSMSService) Send(ctx context.Context, req SendSMSParams) (SMSSendResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.OrganisationPrefix` | `string` | Não | Prefixo curto com o nome da empresa para o cliente reconhecer quem enviou o SMS. |
| `req.Recipient` | `string` | Sim | Número de celular do destinatário com código do país. |
| `req.Sender` | `string` | Sim | Nome ou identificador do remetente exibido no celular do destinatário. |
| `req.Tag` | `json.RawMessage` | Não | Etiqueta atribuída à mensagem para organização e filtro nos relatórios. |
| `req.Type` | `string` | Não | Classificação do SMS enviado (por exemplo, transacional ou marketing). |
| `req.UnicodeEnabled` | `*bool` | Não | Ativa a codificação Unicode para permitir acentos e caracteres especiais no texto. |
| `req.WebURL` | `string` | Não | Endereço (URL) de webhook que a Brevo chamará a cada evento de entrega desta mensagem. |
| `req.Params` | `map[string]any` | Não | Mapa de variáveis em chave e valor para personalizar o modelo de SMS escolhido. |
| `req.TemplateID` | `*int64` | Não | Identificador numérico de um modelo de SMS cadastrado para montar a mensagem. |
| `req.Content` | `json.RawMessage` | Não | Texto da mensagem de SMS que será entregue ao destinatário. |

**Retorno:** `(SMSSendResult, *Response, error)`. Devolve o identificador da mensagem enviada (SMSSendResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MessageID` | `int64` | Identificador numérico atribuído pela Brevo à mensagem enfileirada. |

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
res, _, err := client.TransactionalSMS.Send(ctx, brevo.SendSMSParams{
	Sender:    "Exemplo",
	Recipient: "+15550100",
	Content:   json.RawMessage(`"Seu código de acesso é 482910"`),
	Type:      "transactional",
})
if err != nil {
	return err
}
fmt.Println(res.MessageID)
```

### TransactionalSMS.SendAsync

Envia uma mensagem de SMS transacional para um número de celular pelo endpoint tradicional, retornando contagem de SMS e saldo de créditos. Esta operação envia um SMS real ao cliente final e consome créditos de SMS.

**Quando usar:** Quando o sistema precisa enviar um SMS transacional e já registrar na resposta quantos créditos restam na conta.

**Rota da API:** `POST /transactionalSMS/sms`

```go
func (s *TransactionalSMSService) SendAsync(ctx context.Context, req SendSMSParams) (SMSSendAsyncResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.OrganisationPrefix` | `string` | Não | Prefixo curto com o nome da empresa para identificar o remetente no início da mensagem. |
| `req.Recipient` | `string` | Sim | Número de celular do destinatário com código do país. |
| `req.Sender` | `string` | Sim | Nome ou identificador do remetente exibido no celular do cliente. |
| `req.Tag` | `json.RawMessage` | Não | Etiqueta aplicada à mensagem para consulta posterior em relatórios. |
| `req.Type` | `string` | Não | Classificação do SMS enviado (por exemplo, transacional ou marketing). |
| `req.UnicodeEnabled` | `*bool` | Não | Ativa a codificação Unicode para suportar acentos e símbolos especiais. |
| `req.WebURL` | `string` | Não | Endereço (URL) de webhook chamado pela Brevo para notificar eventos de entrega da mensagem. |
| `req.Params` | `map[string]any` | Não | Mapa de variáveis em chave e valor para preencher os campos dinâmicos do modelo de SMS. |
| `req.TemplateID` | `*int64` | Não | Identificador numérico do modelo de SMS usado na composição da mensagem. |
| `req.Content` | `json.RawMessage` | Não | Texto da mensagem de SMS enviada ao destinatário. |

**Retorno:** `(SMSSendAsyncResult, *Response, error)`. Devolve o identificador da mensagem, referência, quantidade de SMS, créditos usados e saldo restante (SMSSendAsyncResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MessageID` | `int64` | Identificador numérico gerado pela Brevo para rastrear a mensagem enviada. |
| `Reference` | `string` | Referência textual associada ao envio da mensagem SMS. |
| `RemainingCredits` | `Decimal` | Saldo restante de créditos de SMS na conta após o envio. |
| `SMSCount` | `int64` | Quantidade de partes de SMS necessárias para transmitir o texto completo. |
| `UsedCredits` | `Decimal` | Quantidade de créditos de SMS consumidos por esta mensagem. |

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
res, _, err := client.TransactionalSMS.SendAsync(ctx, brevo.SendSMSParams{
	Sender:    "Exemplo",
	Recipient: "+15550100",
	Content:   json.RawMessage(`"Pedido PED-1042 saiu para entrega"`),
	Type:      "transactional",
})
if err != nil {
	return err
}
fmt.Println(res.MessageID, res.RemainingCredits)
```

