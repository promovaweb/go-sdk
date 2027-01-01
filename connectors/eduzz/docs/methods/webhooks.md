# Webhooks (Eduzz SDK para Go)

Gestão das assinaturas de webhooks da Eduzz, origens de eventos, chave secreta de assinatura HMAC-SHA256 e disparos de teste.

### Webhooks.CreateSubscription

Cadastra uma nova assinatura de webhook apontando para a URL HTTPS do seu servidor. Não repete automaticamente em falha.

**Quando usar:** Use para passar a receber notificações automáticas de vendas, assinaturas ou eventos de cursos.

**Rota da API:** `POST /webhook/v1/subscription`

```go
func (s *WebhooksService) CreateSubscription(ctx context.Context, in WebhookSubscriptionInput) (WebhookSubscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.Name` | `string` | Sim | Nome descritivo da assinatura no painel. |
| `in.URL` | `string` | Sim | Endereço HTTPS do seu servidor receptor. |
| `in.Events.Name` | `WebhookEventType` | Sim | Nome completo do evento (por exemplo, myeduzz.invoice_paid). |
| `in.Filters.Metadata` | `string` | Não | Nome do metadado usado para filtrar entregas (por exemplo, product_id). |
| `in.Filters.Values` | `[]string` | Não | Lista de valores permitidos para disparar o webhook. |

**Retorno:** `(WebhookSubscription, *Response, error)`. Devolve a assinatura criada (WebhookSubscription) com ID, status e eventos configurados, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da assinatura de webhook. |
| `Name` | `string` | Nome descritivo da assinatura. |
| `SecretID` | `string` | Identificador da chave secreta usada para assinar as entregas. |
| `Events` | `[]WebhookEventRef` | Lista de eventos assinados. |
| `URL` | `string` | Endereço HTTPS que recebe os eventos. |
| `Status` | `string` | Situação atual da assinatura (ativa ou inativa). |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
sub, _, err := client.Webhooks.CreateSubscription(ctx, eduzz.WebhookSubscriptionInput{
	Name:   "ERP Vendas",
	URL:    "https://example.com/webhooks/eduzz",
	Events: []eduzz.WebhookEventRef{{Name: "myeduzz.invoice_paid"}},
})
if err != nil {
	return err
}
fmt.Println(sub.ID, sub.Status)
```

### Webhooks.DeleteSubscriptionByID

Remove permanentemente uma assinatura de webhook pelo identificador. Não pode ser desfeita e interrompe entregas para o endpoint. Nunca repete automaticamente.

**Quando usar:** Use para excluir definitivamente um webhook específico.

**Rota da API:** `DELETE /webhook/v1/subscription/{id}`

```go
func (s *WebhooksService) DeleteSubscriptionByID(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a exclusão.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
resp, err := client.Webhooks.DeleteSubscriptionByID(ctx, "sub-wh-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Webhooks.DeleteSubscriptionByURL

Remove permanentemente assinaturas de webhook associadas à URL configurada. Não pode ser desfeita e interrompe entregas. Nunca repete automaticamente.

**Quando usar:** Use para limpar webhooks vinculados a um endereço que foi desativado.

**Rota da API:** `DELETE /webhook/v1/subscription`

```go
func (s *WebhooksService) DeleteSubscriptionByURL(ctx context.Context) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando a exclusão.

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
resp, err := client.Webhooks.DeleteSubscriptionByURL(ctx)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Webhooks.GetOriginSample

Retorna um payload de exemplo oficial para um tipo de evento de webhook da Eduzz.

**Quando usar:** Use para inspecionar a estrutura real de um evento antes de escrever o código que o processa.

**Rota da API:** `GET /webhook/v1/origin/sample/{event}`

```go
func (s *WebhooksService) GetOriginSample(ctx context.Context, event WebhookEventType) (WebhookEvent, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `event` | `WebhookEventType` | Sim | Nome do tipo de evento de webhook para consultar o exemplo. |

**Retorno:** `(WebhookEvent, *Response, error)`. Devolve um evento de exemplo (WebhookEvent) preenchido pela Eduzz e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da entrega do webhook, usado para deduplicação. |
| `Event` | `WebhookEventType` | Nome do evento disparado pela Eduzz. |
| `Data` | `json.RawMessage` | Corpo JSON bruto específico do evento recebido. |
| `SentDate` | `string` | Data e hora em que a Eduzz enviou a notificação. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
sample, _, err := client.Webhooks.GetOriginSample(ctx, eduzz.WebhookEventPing)
if err != nil {
	return err
}
fmt.Println(sample.Event, len(sample.Data))
```

### Webhooks.GetSecret

Consulta a chave secreta usada pela Eduzz para assinar os webhooks com HMAC-SHA256.

**Quando usar:** Use para obter a chave que será passada a VerifyWebhook, ParseWebhook e ParseWebhookRequest.

**Rota da API:** `GET /webhook/v1/secret`

```go
func (s *WebhooksService) GetSecret(ctx context.Context) (WebhookSecret, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |

**Retorno:** `(WebhookSecret, *Response, error)`. Devolve os dados da chave de webhook (WebhookSecret) com o segredo encapsulado em Secret e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da chave secreta. |
| `Name` | `string` | Nome descritivo da chave. |
| `AppID` | `string` | Identificador do aplicativo associado à chave. |
| `Secret` | `Secret` | Valor secreto encapsulado em Secret para passar em VerifyWebhook e ParseWebhook. |
| `Default` | `bool` | Indica se esta é a chave padrão usada nos webhooks da conta. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
sec, _, err := client.Webhooks.GetSecret(ctx)
if err != nil {
	return err
}
fmt.Println(sec.ID, sec.Default)
```

### Webhooks.ListOrigins

Lista as origens de eventos de webhook disponíveis na Eduzz (como MyEduzz, Nutror e Alpaclass) e seus respectivos eventos.

**Quando usar:** Use para descobrir dinamicamente quais eventos cada produto da Eduzz oferece para assinatura.

**Rota da API:** `GET /webhook/v1/origin`

```go
func (s *WebhooksService) ListOrigins(ctx context.Context) ([]WebhookOrigin, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |

**Retorno:** `([]WebhookOrigin, *Response, error)`. Devolve a lista de origens (slice de WebhookOrigin) com os eventos disponíveis e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da origem de eventos. |
| `Name` | `string` | Nome do produto emissor (como MyEduzz ou Nutror). |
| `Prefix` | `string` | Prefixo usado nos nomes dos eventos desta origem. |
| `Events` | `[]WebhookOriginEvent` | Lista de eventos disponíveis nesta origem. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
origens, _, err := client.Webhooks.ListOrigins(ctx)
if err != nil {
	return err
}
fmt.Println(len(origens))
```

### Webhooks.ListSubscriptions

Lista as assinaturas de webhook cadastradas na conta, com filtro opcional por ID ou e-mail.

**Quando usar:** Use para auditar endpoints ativos, eventos assinados e descobrir o ID de um webhook.

**Rota da API:** `GET /webhook/v1/subscription`

```go
func (s *WebhooksService) ListSubscriptions(ctx context.Context, opts ListWebhookSubscriptionsOptions) ([]WebhookSubscriptionSummary, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.ID` | `string` | Não | Filtra por identificador específico de assinatura de webhook. |
| `opts.Email` | `string` | Não | Filtra assinaturas vinculadas a um e-mail. |

**Retorno:** `([]WebhookSubscriptionSummary, *Response, error)`. Devolve a lista de assinaturas de webhook (slice de WebhookSubscriptionSummary) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da assinatura. |
| `SecretID` | `string` | Identificador da chave secreta associada. |
| `Name` | `string` | Nome descritivo da assinatura. |
| `Status` | `string` | Situação atual da assinatura. |
| `URL` | `string` | Endereço HTTPS configurado para entrega. |
| `Events` | `[]WebhookEventType` | Lista de eventos assinados. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
subs, _, err := client.Webhooks.ListSubscriptions(ctx, eduzz.ListWebhookSubscriptionsOptions{})
if err != nil {
	return err
}
fmt.Println(len(subs))
```

### Webhooks.SendSample

Dispara uma entrega de exemplo real para testar uma assinatura de webhook cadastrada. Não repete automaticamente.

**Quando usar:** Use para validar que seu servidor recebe a requisição, verifica x-signature e responde HTTP 200.

**Rota da API:** `POST /webhook/v1/subscription/sample`

```go
func (s *WebhooksService) SendSample(ctx context.Context, in SendWebhookSampleInput) (WebhookSampleResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.SubscriptionID` | `string` | Sim | Identificador da assinatura de webhook que receberá o disparo. |
| `in.Event` | `WebhookEventType` | Sim | Tipo de evento de exemplo que será enviado ao endpoint. |

**Retorno:** `(WebhookSampleResult, *Response, error)`. Devolve o resultado da entrega de teste (WebhookSampleResult) com status HTTP, tempo de resposta e corpo, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `StatusCode` | `int` | Código HTTP devolvido pelo seu servidor ao receber o teste. |
| `Body` | `string` | Corpo da resposta devolvida pelo seu servidor. |
| `TimeTaken` | `int64` | Tempo total gasto na entrega de teste. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.Webhooks.SendSample(ctx, eduzz.SendWebhookSampleInput{
	SubscriptionID: "sub-wh-123",
	Event:          eduzz.WebhookEventPing,
})
if err != nil {
	return err
}
fmt.Println(res.StatusCode, res.TimeTaken)
```

### Webhooks.UpdateSubscription

Atualiza o nome, a URL, os eventos ou os filtros de uma assinatura de webhook existente. Não repete automaticamente.

**Quando usar:** Use ao migrar o endereço receptor ou adicionar novos eventos a um webhook já cadastrado.

**Rota da API:** `PUT /webhook/v1/subscription/{subscriptionId}`

```go
func (s *WebhooksService) UpdateSubscription(ctx context.Context, subscriptionID string, in WebhookSubscriptionInput) (WebhookSubscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `subscriptionID` | `string` | Sim | Identificador da assinatura de webhook na Eduzz. |
| `in.Name` | `string` | Sim | Nome descritivo da assinatura no painel. |
| `in.URL` | `string` | Sim | Endereço HTTPS do seu servidor receptor. |
| `in.Events.Name` | `WebhookEventType` | Sim | Nome completo do evento (por exemplo, myeduzz.invoice_paid). |
| `in.Filters.Metadata` | `string` | Não | Nome do metadado usado para filtrar entregas (por exemplo, product_id). |
| `in.Filters.Values` | `[]string` | Não | Lista de valores permitidos para disparar o webhook. |

**Retorno:** `(WebhookSubscription, *Response, error)`. Devolve a assinatura atualizada (WebhookSubscription) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da assinatura de webhook. |
| `Name` | `string` | Nome descritivo da assinatura. |
| `SecretID` | `string` | Identificador da chave secreta usada para assinar as entregas. |
| `Events` | `[]WebhookEventRef` | Lista de eventos assinados. |
| `URL` | `string` | Endereço HTTPS que recebe os eventos. |
| `Status` | `string` | Situação atual da assinatura (ativa ou inativa). |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
sub, _, err := client.Webhooks.UpdateSubscription(ctx, "sub-wh-123", eduzz.WebhookSubscriptionInput{
	Name:   "ERP Vendas v2",
	URL:    "https://example.com/webhooks/eduzz-v2",
	Events: []eduzz.WebhookEventRef{{Name: "myeduzz.invoice_paid"}},
})
if err != nil {
	return err
}
fmt.Println(sub.ID, sub.URL)
```

### Webhooks.UpdateSubscriptionStatus

Ativa ou desativa uma assinatura de webhook sem apagá-la. Não repete automaticamente.

**Quando usar:** Use para pausar temporariamente entregas durante manutenção do seu servidor.

**Rota da API:** `POST /webhook/v1/subscription/{id}/status`

```go
func (s *WebhooksService) UpdateSubscriptionStatus(ctx context.Context, id string, in UpdateWebhookStatusInput) (WebhookIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |
| `in.Status` | `string` | Sim | Estado desejado para a assinatura (como active ou inactive). |

**Retorno:** `(WebhookIDResult, *Response, error)`. Devolve o identificador da assinatura atualizada (WebhookIDResult) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da assinatura de webhook atualizada. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
res, _, err := client.Webhooks.UpdateSubscriptionStatus(ctx, "sub-wh-123", eduzz.UpdateWebhookStatusInput{
	Status: "inactive",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

