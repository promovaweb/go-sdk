# Webhooks (Brevo SDK para Go)

Cria, lista, atualiza, exporta histórico e remove webhooks configurados na conta Brevo.

### Webhooks.Create

Cria um novo webhook na conta para que a Brevo envie notificações automáticas ao seu servidor sempre que os eventos escolhidos acontecerem.

**Quando usar:** Ao cadastrar automaticamente o endereço do seu sistema para receber avisos de entrega, cliques ou rejeições em tempo real.

**Rota da API:** `POST /webhooks`

```go
func (s *WebhooksService) Create(ctx context.Context, req CreateWebhookParams) (IDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Auth.Token` | `Secret` | Não | Token secreto enviado pela Brevo para autenticar as requisições no seu servidor. |
| `req.Auth.Type` | `string` | Não | Tipo de autenticação usado na chamada ao endereço do webhook. |
| `req.Batched` | `*bool` | Não | Quando verdadeiro, agrupa vários eventos em lote em uma mesma requisição ao seu servidor. |
| `req.Channel` | `string` | Não | Canal de comunicação monitorado pelo webhook (como e-mail ou SMS). |
| `req.Description` | `string` | Não | Descrição interna para lembrar a finalidade do webhook no painel. |
| `req.Domain` | `string` | Não | Domínio de recebimento (inbound) obrigatório quando o webhook escuta eventos de entrada. |
| `req.Events` | `[]string` | Não | Lista de eventos que disparam o envio de notificações para este webhook. |
| `req.Headers.Key` | `string` | Não | Nome de cada cabeçalho HTTP personalizado enviado junto com a requisição do webhook. |
| `req.Headers.Value` | `string` | Não | Valor de cada cabeçalho HTTP personalizado enviado junto com a requisição do webhook. |
| `req.Type` | `string` | Não | Categoria do webhook (por exemplo, transacional, marketing ou inbound). |
| `req.URL` | `string` | Sim | Endereço (URL) do seu servidor que vai receber as notificações da Brevo. |

**Retorno:** `(IDResult, *Response, error)`. Devolve o identificador do webhook criado (IDResult), a resposta HTTP e um erro se a operação falhar.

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
res, _, err := client.Webhooks.Create(ctx, brevo.CreateWebhookParams{
	URL:         "https://app.example.com/webhook",
	Description: "Eventos transacionais",
	Type:        "transactional",
	Events:      []string{"delivered", "hardBounce"},
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Webhooks.Delete

Exclui permanentemente um webhook da conta, interrompendo o envio de notificações para esse endereço. Esta ação não pode ser desfeita.

**Quando usar:** Para desativar definitivamente um destino de notificações que saiu de operação ou foi substituído.

**Rota da API:** `DELETE /webhooks/{webhookId}`

```go
func (s *WebhooksService) Delete(ctx context.Context, webhookID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `webhookID` | `int64` | Sim | Identificador numérico do webhook que será excluído. |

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
resp, err := client.Webhooks.Delete(ctx, 42)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Webhooks.Export

Solicita a exportação em segundo plano do histórico de eventos de webhooks em formato CSV, enviando o link do arquivo quando ficar pronto.

**Quando usar:** Para gerar uma planilha CSV com o histórico de eventos de webhook de um período e recebê-la por callback.

**Rota da API:** `POST /webhooks/export`

```go
func (s *WebhooksService) Export(ctx context.Context, req WebhooksExportParams) (ProcessIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Days` | `*int64` | Não | Quantidade positiva de dias recentes, incluindo hoje, considerada na exportação. |
| `req.Email` | `string` | Não | Filtra o histórico exportado para um endereço de e-mail específico. |
| `req.EndDate` | `string` | Não | Data final do período de exportação, obrigatória quando StartDate for informado. |
| `req.Event` | `string` | Não | Filtra o histórico exportado por um tipo específico de evento. |
| `req.MessageID` | `string` | Não | Filtra o histórico exportado pelo identificador de uma mensagem específica. |
| `req.NotifyURL` | `string` | Não | Endereço (URL) que receberá a notificação com o link para baixar o arquivo CSV. |
| `req.Sort` | `string` | Não | Ordem de classificação dos registros exportados (asc ou desc). |
| `req.StartDate` | `string` | Não | Data inicial do período de exportação, obrigatória quando EndDate for informado. |
| `req.Type` | `string` | Não | Filtra o histórico conforme o tipo de webhook. |
| `req.WebhookID` | `*int64` | Não | Identificador numérico de um webhook específico para limitar o histórico exportado. |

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
res, _, err := client.Webhooks.Export(ctx, brevo.WebhooksExportParams{
	Type:      "transactional",
	Event:     "delivered",
	StartDate: "2026-05-01",
	EndDate:   "2026-05-07",
	NotifyURL: "https://app.example.com/webhook",
})
if err != nil {
	return err
}
fmt.Println(res.ProcessID)
```

### Webhooks.Get

Consulta os detalhes e a configuração atual de um webhook específico.

**Quando usar:** Para inspecionar a URL, os eventos assinados e a autenticação configurada em um webhook específico.

**Rota da API:** `GET /webhooks/{webhookId}`

```go
func (s *WebhooksService) Get(ctx context.Context, webhookID int64) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `webhookID` | `int64` | Sim | Identificador numérico do webhook que você deseja consultar. |

**Retorno:** `(Webhook, *Response, error)`. Devolve os dados do webhook (Webhook), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Auth` | `*WebhookAuth` | Detalhes de autenticação configurados para proteger as chamadas enviadas ao webhook. |
| `Batched` | `bool` | Indica se a Brevo agrupa eventos e envia notificações em lote para este webhook. |
| `CreatedAt` | `string` | Data e hora em UTC em que o webhook foi criado. |
| `Description` | `string` | Texto descritivo configurado para identificar o propósito do webhook. |
| `Events` | `[]string` | Lista de eventos da Brevo que disparam chamadas para este webhook. |
| `Headers` | `[]KeyValue` | Cabeçalhos HTTP personalizados configurados para acompanhar as requisições do webhook. |
| `ID` | `int64` | Identificador numérico único do webhook na Brevo. |
| `ModifiedAt` | `string` | Data e hora em UTC da última alteração feita no webhook. |
| `Type` | `string` | Categoria do webhook na Brevo, podendo ser marketing, transactional ou inbound. |
| `Domain` | `string` | Domínio de entrada configurado, retornado apenas para webhooks do tipo inbound. |
| `URL` | `string` | Endereço web que recebe as requisições HTTP enviadas pela Brevo. |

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
wh, _, err := client.Webhooks.Get(ctx, 42)
if err != nil {
	return err
}
fmt.Println(wh.URL, len(wh.Events))
```

### Webhooks.List

Lista todos os webhooks cadastrados na conta, com opção de filtrar por tipo.

**Quando usar:** Ao auditar todos os endpoints configurados na conta ou verificar se um webhook já existe antes de criar outro.

**Rota da API:** `GET /webhooks`

```go
func (s *WebhooksService) List(ctx context.Context, opts *WebhooksListOptions) (WebhookList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Type` | `string` | Não | Filtra os webhooks por categoria (como transacional, marketing ou inbound). |
| `opts.Sort` | `string` | Não | Ordem de classificação dos webhooks retornados. |

**Retorno:** `(WebhookList, *Response, error)`. Devolve a lista de webhooks encontrados (WebhookList), a resposta HTTP e um erro se a operação falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Webhooks` | `[]Webhook` | Lista com todos os webhooks configurados na conta. |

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
res, _, err := client.Webhooks.List(ctx, &brevo.WebhooksListOptions{
	Type: "transactional",
	Sort: "desc",
})
if err != nil {
	return err
}
fmt.Println(len(res.Webhooks))
```

### Webhooks.Update

Atualiza a configuração de um webhook existente, como URL de destino, eventos escutados, autenticação e cabeçalhos.

**Quando usar:** Para trocar o endereço de destino, incluir novos eventos ou rotacionar o token de autenticação de um webhook.

**Rota da API:** `PUT /webhooks/{webhookId}`

```go
func (s *WebhooksService) Update(ctx context.Context, webhookID int64, req UpdateWebhookParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `webhookID` | `int64` | Sim | Identificador numérico do webhook que será atualizado. |
| `req.Auth.Token` | `Secret` | Não | Novo token secreto usado para autenticar as requisições enviadas ao seu servidor. |
| `req.Auth.Type` | `string` | Não | Novo tipo de autenticação configurado para o webhook. |
| `req.Batched` | `*bool` | Não | Atualiza se os eventos devem ser enviados agrupados em lote ou individualmente. |
| `req.Description` | `string` | Não | Nova descrição interna do webhook. |
| `req.Domain` | `string` | Não | Novo domínio de entrada (inbound) associado ao webhook, quando aplicável. |
| `req.Events` | `[]string` | Não | Nova lista de eventos que disparam notificações para este webhook. |
| `req.Headers.Key` | `string` | Não | Nome de cada cabeçalho HTTP personalizado enviado nas notificações. |
| `req.Headers.Value` | `string` | Não | Valor de cada cabeçalho HTTP personalizado enviado nas notificações. |
| `req.URL` | `string` | Não | Novo endereço (URL) do servidor que receberá as chamadas do webhook. |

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
resp, err := client.Webhooks.Update(ctx, 42, brevo.UpdateWebhookParams{
	URL:    "https://app.example.com/webhook/v2",
	Events: []string{"delivered", "opened", "click"},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

