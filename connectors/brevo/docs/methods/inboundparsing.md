# InboundParsing (Brevo SDK para Go)

Consulta e baixa e-mails recebidos e anexos processados pelo serviço de entrada da Brevo.

### InboundParsing.DownloadAttachment

Baixa um anexo de um e-mail recebido pelo serviço de leitura de entrada (Inbound Parsing) e grava os bytes diretamente no destino informado.

**Quando usar:** Baixar o arquivo anexado a um e-mail recebido pelo webhook de entrada aplicando um limite seguro de tamanho.

**Rota da API:** `GET /inbound/attachments/{downloadToken}`

```go
func (s *InboundParsingService) DownloadAttachment(ctx context.Context, downloadToken string, dst io.Writer, opts *DownloadOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `downloadToken` | `string` | Sim | Token de download fornecido no evento ou webhook do e-mail recebido para autorizar a busca do anexo. |
| `dst` | `io.Writer` | Sim | Destino de escrita (io.Writer), como um arquivo em disco ou buffer em memória, onde os bytes do anexo serão gravados. |
| `opts.MaxBytes` | `int64` | Não | Limite opcional de tamanho em bytes aceito durante o download para proteger a aplicação contra arquivos maiores que o esperado. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo após a gravação do anexo e um eventual erro.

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
var buf bytes.Buffer
resp, err := client.InboundParsing.DownloadAttachment(ctx, "tok_anexo_01", &buf, &brevo.DownloadOptions{
	MaxBytes: 5 << 20,
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode, buf.Len())
```

### InboundParsing.GetEvent

Consulta o histórico detalhado de eventos de processamento de um e-mail recebido específico.

**Quando usar:** Auditar remetente, anexos e etapas de entrega de uma mensagem recebida pelo processamento de entrada.

**Rota da API:** `GET /inbound/events/{uuid}`

```go
func (s *InboundParsingService) GetEvent(ctx context.Context, uuid string) (InboundGetEventResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `uuid` | `string` | Sim | Identificador único (UUID) do e-mail recebido cujo histórico será consultado. |

**Retorno:** `(InboundGetEventResult, *Response, error)`. Devolve o histórico de eventos do e-mail recebido, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Attachments` | `[]InboundGetEventResultAttachmentItem` | Lista de arquivos anexados ao e-mail recebido. |
| `DeliveredAt` | `*string` | Data e hora em que o e-mail recebido foi entregue com sucesso ao webhook do cliente. |
| `Logs` | `[]InboundGetEventResultLogItem` | Histórico de eventos que mostram o ciclo de vida do e-mail recebido dentro da plataforma Brevo. |
| `MessageID` | `string` | Valor do cabeçalho Message-ID do e-mail recebido. |
| `ReceivedAt` | `string` | Data e hora em que o e-mail chegou ao servidor SMTP da Brevo. |
| `Recipient` | `string` | Endereço de e-mail do destinatário da mensagem recebida. |
| `Sender` | `string` | Endereço de e-mail de quem enviou a mensagem recebida. |
| `Subject` | `string` | Valor do cabeçalho Subject (assunto) do e-mail recebido. |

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
ev, _, err := client.InboundParsing.GetEvent(ctx, "evt-uuid-01")
if err != nil {
	return err
}
fmt.Println(ev.Sender, ev.Subject, len(ev.Logs))
```

### InboundParsing.ListEvents

Lista os eventos registrados para todos os e-mails recebidos pelo recurso de leitura de entrada da conta.

**Quando usar:** Acompanhe as mensagens recebidas por e-mail na conta para auditar entregas, depurar respostas de clientes ou alimentar um painel de suporte.

**Rota da API:** `GET /inbound/events`

```go
func (s *InboundParsingService) ListEvents(ctx context.Context, opts *InboundListEventsOptions) (InboundListEventsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Sender` | `string` | Não | Endereço de e-mail do remetente usado para filtrar apenas mensagens recebidas dele. |
| `opts.StartDate` | `string` | Não | Data inicial do período de recebimento a consultar. |
| `opts.EndDate` | `string` | Não | Data final do período de recebimento a consultar. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de eventos retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada para navegar entre páginas de resultados. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos eventos retornados. |

**Retorno:** `(InboundListEventsResult, *Response, error)`. Devolve a lista de eventos dos e-mails recebidos, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Events` | `[]InboundListEventsResultEventItem` | Coleção de eventos de e-mails recebidos que atendem aos filtros informados. |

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
out, _, err := client.InboundParsing.ListEvents(ctx, &brevo.InboundListEventsOptions{
	Sender:    "ana@example.com",
	StartDate: "2026-01-01",
	EndDate:   "2026-01-31",
	Limit:     &limit,
	Sort:      "desc",
})
if err != nil {
	return err
}
fmt.Println(out)
```

