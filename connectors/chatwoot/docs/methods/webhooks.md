# Webhooks (Chatwoot SDK para Go)

Cria, lista, atualiza e remove assinaturas de webhooks da conta no Chatwoot.

### Webhooks.Create

Cadastra uma nova assinatura de webhook na conta para receber notificações HTTP dos eventos escolhidos. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao integrar o Chatwoot a um backend próprio para reagir em tempo real a novas mensagens ou mudanças de conversa.

**Rota da API:** `POST /api/v1/accounts/{account_id}/webhooks`

```go
func (s *WebhooksService) Create(ctx context.Context, accountID int64, in WebhookCreate) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `in.URL` | `string` | Sim | Endereço HTTPS de destino que receberá as requisições POST enviadas pelo Chatwoot. |
| `in.Name` | `*string` | Não | Rótulo opcional para identificar facilmente o webhook no painel. |
| `in.Subscriptions` | `[]WebhookEventType` | Sim | Lista de tipos de eventos do Chatwoot que disparam envios para esse webhook (por exemplo, conversation_created ou message_created). |

**Retorno:** `(Webhook, *Response, error)`. Devolve a assinatura de webhook criada (incluindo o segredo de assinatura quando retornado), a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o webhook cadastrado. |
| `AccountID` | `int64` | Número identificador da conta dona do webhook. |
| `Name` | `string` | Nome opcional usado para identificar este webhook no painel. |
| `URL` | `string` | Endereço HTTPS da sua aplicação que recebe as requisições POST do Chatwoot. |
| `Subscriptions` | `[]WebhookEventType` | Lista de tipos de eventos assinados que disparam envios para este webhook. |
| `Secret` | `Secret` | Segredo de assinatura devolvido pelo servidor para validar a autenticidade das entregas, protegido como Secret. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
name := "Eventos CRM"
hook, _, err := client.Webhooks.Create(ctx, 1, chatwoot.WebhookCreate{
	Name: &name,
	URL:  "https://app.example.com/webhook",
	Subscriptions: []chatwoot.WebhookEventType{
		chatwoot.WebhookEventMessageCreated,
	},
})
if err != nil {
	return err
}
_ = hook
```

### Webhooks.Delete

Exclui permanentemente uma assinatura de webhook da conta. Esta ação não pode ser desfeita e nunca é repetida automaticamente em caso de falha.

**Quando usar:** Ao desativar um endpoint receptor antigo para interromper entregas HTTP desnecessárias.

**Rota da API:** `DELETE /api/v1/accounts/{account_id}/webhooks/{webhook_id}`

```go
func (s *WebhooksService) Delete(ctx context.Context, accountID, webhookID int64) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `webhookID` | `int64` | Sim | Identificador numérico da assinatura de webhook que será excluída permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da exclusão e um erro se a chamada falhar.

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
_, err := client.Webhooks.Delete(ctx, 1, 12)
if err != nil {
	return err
}
```

### Webhooks.List

Lista todas as assinaturas de webhook cadastradas na conta.

**Quando usar:** Para conferir quais URLs estão recebendo eventos da conta e quais tipos de evento cada uma assina.

**Rota da API:** `GET /api/v1/accounts/{account_id}/webhooks`

```go
func (s *WebhooksService) List(ctx context.Context, accountID int64) ([]Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |

**Retorno:** `([]Webhook, *Response, error)`. Devolve a lista de webhooks da conta, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o webhook cadastrado. |
| `AccountID` | `int64` | Número identificador da conta dona do webhook. |
| `Name` | `string` | Nome opcional usado para identificar este webhook no painel. |
| `URL` | `string` | Endereço HTTPS da sua aplicação que recebe as requisições POST do Chatwoot. |
| `Subscriptions` | `[]WebhookEventType` | Lista de tipos de eventos assinados que disparam envios para este webhook. |
| `Secret` | `Secret` | Segredo de assinatura devolvido pelo servidor para validar a autenticidade das entregas, protegido como Secret. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
hooks, _, err := client.Webhooks.List(ctx, 1)
if err != nil {
	return err
}
_ = hooks
```

### Webhooks.Update

Atualiza parcialmente o nome, o endereço de destino ou a lista de eventos assinados de um webhook existente. O SDK nunca repete esta operação automaticamente em caso de falha.

**Quando usar:** Ao migrar a URL de destino de um webhook ou incluir novos eventos na assinatura existente.

**Rota da API:** `PATCH /api/v1/accounts/{account_id}/webhooks/{webhook_id}`

```go
func (s *WebhooksService) Update(ctx context.Context, accountID, webhookID int64, in WebhookUpdate) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `accountID` | `int64` | Sim | Identificador numérico da conta no Chatwoot onde a operação será executada. |
| `webhookID` | `int64` | Sim | Identificador numérico da assinatura de webhook que será atualizada. |
| `in.URL` | `*string` | Não | Novo endereço HTTPS que receberá as requisições POST do Chatwoot. |
| `in.Name` | `*string` | Não | Novo rótulo de identificação do webhook. |
| `in.Subscriptions` | `[]WebhookEventType` | Não | Nova lista completa de tipos de eventos assinados pelo webhook. |

**Retorno:** `(Webhook, *Response, error)`. Devolve a assinatura de webhook atualizada, a resposta HTTP e um erro se a chamada falhar.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Número único que identifica o webhook cadastrado. |
| `AccountID` | `int64` | Número identificador da conta dona do webhook. |
| `Name` | `string` | Nome opcional usado para identificar este webhook no painel. |
| `URL` | `string` | Endereço HTTPS da sua aplicação que recebe as requisições POST do Chatwoot. |
| `Subscriptions` | `[]WebhookEventType` | Lista de tipos de eventos assinados que disparam envios para este webhook. |
| `Secret` | `Secret` | Segredo de assinatura devolvido pelo servidor para validar a autenticidade das entregas, protegido como Secret. |

**Erros para tratar:**

- `ErrBadRequest`: O Chatwoot recusou a requisição por dados inválidos ou faltantes (HTTP 400). Confira os parâmetros obrigatórios e o formato dos campos antes de tentar novamente.
- `ErrUnauthorized`: Token de acesso ausente ou inválido (HTTP 401). Verifique se o api_access_token ou Bearer token está ativo e compatível com a API usada (Aplicação ou Plataforma).
- `ErrForbidden`: O usuário ou bot autenticado não tem permissão para acessar este recurso (HTTP 403). Revise o papel do agente ou o escopo do token de plataforma.
- `ErrNotFound`: O recurso solicitado não foi encontrado no Chatwoot (HTTP 404). Confirme o accountID e o identificador do item antes de prosseguir.
- `ErrConflict`: Conflito com um registro já existente no Chatwoot (HTTP 409). Consulte o item atual para decidir se deve atualizar em vez de criar novamente.
- `ErrUnprocessableEntity`: O Chatwoot recusou os dados por regra de validação (HTTP 422). Leia o campo Message ou Errors do APIError para corrigir o campo rejeitado.
- `ErrRateLimited`: Limite de requisições do servidor Chatwoot atingido (HTTP 429). Aguarde o intervalo indicado em RetryAfter antes de tentar novamente.
- `ErrServer`: Erro interno no servidor Chatwoot (HTTP 500 a 599). Para consultas, tente novamente após aguardar; para escritas e envios de mensagem, verifique o estado antes de repetir.
- `ErrResponseTooLarge`: A resposta excedeu o limite de bytes configurado em WithMaxResponseBytes. Aumente o limite ou filtre a consulta se o volume for esperado.
- `ErrWriteResponseUnreadable`: O Chatwoot aceitou a escrita com HTTP 2xx, mas a resposta veio vazia, truncada ou ilegível. Consulte o recurso na API antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
targetURL := "https://app.example.com/webhook-v2"
hook, _, err := client.Webhooks.Update(ctx, 1, 12, chatwoot.WebhookUpdate{
	URL: &targetURL,
	Subscriptions: []chatwoot.WebhookEventType{
		chatwoot.WebhookEventConversationCreated,
		chatwoot.WebhookEventMessageCreated,
	},
})
if err != nil {
	return err
}
_ = hook
```

