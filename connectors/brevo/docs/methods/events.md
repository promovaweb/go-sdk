# Events (Brevo SDK para Go)

Registra eventos comportamentais de contatos para disparar automações e segmentações.

### Events.List

Lista os eventos comportamentais registrados na conta, com filtros opcionais por contato, nome do evento ou tipo de objeto.

**Quando usar:** Investigar o histórico de ações registradas por um usuário ou conferir se uma integração de eventos está chegando.

**Rota da API:** `GET /events`

```go
func (s *EventsService) List(ctx context.Context, opts *EventsListOptions) (EventList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.ContactID` | `[]string` | Não | Identificador do contato usado para listar apenas os eventos ligados a ele. |
| `opts.EventName` | `[]string` | Não | Nome do evento usado para filtrar somente ocorrências daquela ação específica. |
| `opts.ObjectType` | `[]string` | Não | Tipo de objeto personalizado usado para restringir os eventos retornados. |
| `opts.StartDate` | `string` | Não | Data inicial do período usado para filtrar os eventos. |
| `opts.EndDate` | `string` | Não | Data final do período usado para filtrar os eventos. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de eventos retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial da listagem para navegar pelas páginas. |

**Retorno:** `(EventList, *Response, error)`. Devolve a lista de eventos encontrados, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Events` | `[]EventListEventItem` | Lista dos eventos encontrados, ordenados pela data do evento da mais recente para a mais antiga. |
| `Count` | `int64` | Quantidade total de eventos que atendem aos filtros aplicados, usada para calcular a paginação. |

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
res, _, err := client.Events.List(ctx, &brevo.EventsListOptions{
	EventName: []string{"checkout_started"},
	StartDate: "2027-01-01",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Events))
```

### Events.Track

Registra um evento personalizado ligado a um contato ou objeto na Brevo, útil para disparar automações e acompanhar ações dos clientes no seu sistema.

**Quando usar:** Registrar uma ação pontual do cliente no aplicativo, como início de checkout, para acionar fluxos automáticos.

**Rota da API:** `POST /events`

```go
func (s *EventsService) Track(ctx context.Context, req TrackEventParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.ContactProperties` | `map[string]json.RawMessage` | Não | Mapa de propriedades em JSON que atualizam ou descrevem o estado do contato ligado ao evento. |
| `req.EventDate` | `string` | Não | Data e hora em formato ISO 8601 indicando quando o evento aconteceu. |
| `req.EventName` | `string` | Sim | Nome identificador da ação ou acontecimento registrado (por exemplo, compra concluída ou carrinho abandonado). |
| `req.EventProperties` | `map[string]json.RawMessage` | Não | Mapa de dados adicionais em JSON com os detalhes específicos do evento registrado. |
| `req.Identifiers.ContactID` | `*int64` | Não | Identificador numérico interno do contato na Brevo associado ao evento. |
| `req.Identifiers.EmailID` | `string` | Não | Endereço de e-mail do contato associado ao evento. |
| `req.Identifiers.ExtID` | `string` | Não | Identificador externo do contato usado pelo sistema da sua empresa. |
| `req.Identifiers.LandlineNumberID` | `string` | Não | Número de telefone fixo do contato associado ao evento. |
| `req.Identifiers.PhoneID` | `string` | Não | Número de telefone celular (SMS) do contato associado ao evento. |
| `req.Identifiers.WhatsAppID` | `string` | Não | Número de WhatsApp do contato associado ao evento. |
| `req.Object.Identifiers.ExtID` | `string` | Não | Identificador externo do registro de objeto personalizado vinculado ao evento. |
| `req.Object.Identifiers.ID` | `string` | Não | Identificador interno na Brevo do registro de objeto personalizado vinculado ao evento. |
| `req.Object.Type` | `string` | Não | Tipo do objeto personalizado associado ao evento. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o registro do evento e um eventual erro.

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
resp, err := client.Events.Track(ctx, brevo.TrackEventParams{
	EventName: "checkout_started",
	Identifiers: brevo.TrackEventParamsIdentifiers{
		EmailID: "ana@example.com",
	},
	EventProperties: map[string]json.RawMessage{
		"total": json.RawMessage("199.90"),
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Events.TrackBatch

Registra vários eventos personalizados em uma única chamada na Brevo, reduzindo o número de requisições quando há alto volume de ações.

**Quando usar:** Enviar um buffer acumulado de eventos comportamentais em uma única chamada para economizar requisições.

**Rota da API:** `POST /events/batch`

```go
func (s *EventsService) TrackBatch(ctx context.Context, req TrackEventsBatchParams) (EventsTrackBatchResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Events.ContactProperties` | `map[string]json.RawMessage` | Não | Mapa de propriedades em JSON que atualizam ou descrevem o estado do contato ligado ao evento. |
| `req.Events.EventDate` | `string` | Não | Data e hora em formato ISO 8601 indicando quando o evento aconteceu. |
| `req.Events.EventName` | `string` | Sim | Nome identificador da ação ou acontecimento registrado (por exemplo, compra concluída ou carrinho abandonado). |
| `req.Events.EventProperties` | `map[string]json.RawMessage` | Não | Mapa de dados adicionais em JSON com os detalhes específicos do evento registrado. |
| `req.Events.Identifiers.ContactID` | `*int64` | Não | Identificador numérico interno do contato na Brevo associado ao evento. |
| `req.Events.Identifiers.EmailID` | `string` | Não | Endereço de e-mail do contato associado ao evento. |
| `req.Events.Identifiers.ExtID` | `string` | Não | Identificador externo do contato usado pelo sistema da sua empresa. |
| `req.Events.Identifiers.LandlineNumberID` | `string` | Não | Número de telefone fixo do contato associado ao evento. |
| `req.Events.Identifiers.PhoneID` | `string` | Não | Número de telefone celular (SMS) do contato associado ao evento. |
| `req.Events.Identifiers.WhatsAppID` | `string` | Não | Número de WhatsApp do contato associado ao evento. |
| `req.Events.Object.Identifiers.ExtID` | `string` | Não | Identificador externo do registro de objeto personalizado vinculado ao evento. |
| `req.Events.Object.Identifiers.ID` | `string` | Não | Identificador interno na Brevo do registro de objeto personalizado vinculado ao evento. |
| `req.Events.Object.Type` | `string` | Não | Tipo do objeto personalizado associado ao evento. |

**Retorno:** `(EventsTrackBatchResult, *Response, error)`. Devolve o resultado do processamento do lote de eventos, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Mensagem de confirmação indicando que o lote de eventos foi recebido. |
| `Count` | `int64` | Quantidade de eventos enfileirados para processamento pela Brevo. |
| `Status` | `string` | Estado geral do processamento da solicitação em lote. |
| `TotalEvents` | `int64` | Quantidade total de eventos enviados na requisição em lote. |
| `SuccessfulEvents` | `int64` | Quantidade de eventos do lote processados com sucesso. |
| `FailedEvents` | `int64` | Quantidade de eventos do lote que não puderam ser processados. |
| `Errors` | `[]EventsTrackBatchResultErrorItem` | Lista de erros detalhando quais eventos do lote falharam e o motivo. |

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
res, _, err := client.Events.TrackBatch(ctx, brevo.TrackEventsBatchParams{
	Events: []brevo.TrackEventsBatchParamsEventItem{
		{
			EventName: "page_viewed",
			Identifiers: brevo.TrackEventsBatchParamsEventItemIdentifiers{
				EmailID: "ana@example.com",
			},
		},
	},
})
if err != nil {
	return err
}
fmt.Println(res.SuccessfulEvents, res.FailedEvents)
```

