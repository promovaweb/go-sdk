# TransactionalWhatsApp (Brevo SDK para Go)

Envia mensagens transacionais via WhatsApp e consulta eventos de entrega.

### TransactionalWhatsApp.ListEvents

Lista eventos individuais (não agregados) de mensagens transacionais de WhatsApp, como envios, entregas, leituras e falhas.

**Quando usar:** Para acompanhar entrega, leitura e eventuais falhas de mensagens transacionais enviadas via WhatsApp.

**Rota da API:** `GET /whatsapp/statistics/events`

```go
func (s *TransactionalWhatsAppService) ListEvents(ctx context.Context, opts *WhatsAppListEventsOptions) (WhatsAppListEventsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de eventos retornados por página. |
| `opts.Offset` | `*int64` | Não | Índice inicial da paginação para percorrer os registros. |
| `opts.StartDate` | `string` | Não | Data inicial do período de busca dos eventos de WhatsApp. |
| `opts.EndDate` | `string` | Não | Data final do período de busca dos eventos de WhatsApp. |
| `opts.Days` | `*int64` | Não | Quantidade de dias recentes, incluindo hoje, para consultar os eventos. |
| `opts.ContactNumber` | `string` | Não | Filtra os eventos para um número de telefone de contato específico. |
| `opts.Event` | `string` | Não | Filtra pelo tipo de evento ocorrido na mensagem. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos eventos retornados. |

**Retorno:** `(WhatsAppListEventsResult, *Response, error)`. Devolve a lista de eventos de WhatsApp encontrados (WhatsAppListEventsResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Events` | `[]WhatsAppListEventsResultEventItem` | Lista de eventos registrados para as mensagens de WhatsApp. |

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
res, _, err := client.TransactionalWhatsApp.ListEvents(ctx, &brevo.WhatsAppListEventsOptions{
	ContactNumber: "+15550100",
	Event:         "delivered",
	Limit:         &limit,
})
if err != nil {
	return err
}
fmt.Println(len(res.Events))
```

### TransactionalWhatsApp.Send

Envia uma mensagem transacional de WhatsApp para um ou mais números usando texto livre ou um modelo aprovado. Esta operação envia mensagens reais aos clientes finais, consome créditos de WhatsApp e nunca é reenviada automaticamente após falha.

**Quando usar:** No envio automático de confirmações, lembretes ou atualizações de pedido diretamente no WhatsApp do cliente.

**Rota da API:** `POST /whatsapp/sendMessage`

```go
func (s *TransactionalWhatsAppService) Send(ctx context.Context, req SendWhatsAppParams) (MessageIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ContactNumbers` | `[]string` | Sim | Lista de números de WhatsApp dos destinatários (com código do país). |
| `req.Params` | `map[string]any` | Não | Mapa de variáveis em chave e valor para personalizar os campos dinâmicos do modelo. |
| `req.SenderNumber` | `string` | Não | Número de WhatsApp remetente configurado na conta (com código do país). |
| `req.TemplateID` | `*int64` | Não | Identificador numérico do modelo de WhatsApp aprovado (quando informado, substitui o campo de texto livre). |
| `req.Text` | `string` | Não | Texto livre da mensagem enviada quando não é utilizado um modelo. |

**Retorno:** `(MessageIDResult, *Response, error)`. Devolve o identificador da mensagem enviada (MessageIDResult), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MessageID` | `string` | Identificador único gerado pela plataforma para acompanhar a mensagem enviada. |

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
templateID := int64(15)
res, _, err := client.TransactionalWhatsApp.Send(ctx, brevo.SendWhatsAppParams{
	SenderNumber:   "+15550199",
	ContactNumbers: []string{"+15550100"},
	TemplateID:     &templateID,
	Params:         map[string]any{"nome": "Ana"},
})
if err != nil {
	return err
}
fmt.Println(res.MessageID)
```

