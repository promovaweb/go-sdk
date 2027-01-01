# WebhookSubscriptions (Composio SDK para Go)

Gestão das assinaturas de webhook da conta, tipos de evento disponíveis e rotação do segredo de assinatura.

### WebhookSubscriptions.All

Percorre automaticamente todas as páginas de assinaturas de webhook da conta.

**Quando usar:** Use quando precisar listar todas as assinaturas sem controlar o cursor.

**Rota da API:** Iterador local que chama WebhookSubscriptions.List página a página até o fim.

```go
func (s *WebhookSubscriptionsService) All(ctx context.Context, opts *WebhookSubListOptions) iter.Seq2[WebhookSubscription, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `iter.Seq2[WebhookSubscription, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma assinatura de webhook por vez.

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
for sub, err := range client.WebhookSubscriptions.All(ctx, nil) {
	if err != nil {
		return err
	}
	fmt.Println(sub.ID, sub.WebhookURL)
}
```

### WebhookSubscriptions.Create

Cria uma nova assinatura de webhook apontando para a URL HTTPS do seu servidor. Não repete automaticamente.

**Quando usar:** Use para receber eventos de gatilhos e execuções da Composio em tempo real.

**Rota da API:** `POST /api/v3.1/webhook_subscriptions`

```go
func (s *WebhookSubscriptionsService) Create(ctx context.Context, in WebhookSubCreateRequest) (WebhookSubscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `in.EnabledEvents` | `[]string` | Sim | Lista de tipos de eventos habilitados na assinatura de webhook. |
| `in.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |
| `in.WebhookURL` | `string` | Sim | URL HTTPS do seu servidor que receberá as entregas de webhook. |

**Retorno:** `(WebhookSubscription, *Response, error)`. Devolve a assinatura criada (WebhookSubscription) com ID e segredo inicial em Secret, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `EnabledEvents` | `[]string` | Lista de tipos de eventos habilitados na assinatura de webhook. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Secret` | `Secret` | Segredo criptográfico protegido em Secret. |
| `UpdatedAt` | `string` | Data e hora da última alteração do registro. |
| `Version` | `string` | Versão do esquema, toolkit ou configuração. |
| `WebhookURL` | `string` | URL HTTPS do seu servidor que receberá as entregas de webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
sub, _, err := client.WebhookSubscriptions.Create(ctx, composio.WebhookSubCreateRequest{
	WebhookURL:    "https://example.com/webhooks/composio",
	EnabledEvents: []string{"composio.trigger.message"},
})
if err != nil {
	return err
}
fmt.Println(sub.ID)
```

### WebhookSubscriptions.Delete

Remove permanentemente uma assinatura de webhook. Atenção: ação irreversível que encerra as entregas para o endpoint. Nunca repete automaticamente.

**Quando usar:** Use para apagar definitivamente uma assinatura de webhook desativada.

**Rota da API:** `DELETE /api/v3.1/webhook_subscriptions/{id}`

```go
func (s *WebhookSubscriptionsService) Delete(ctx context.Context, id string) (SuccessResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |

**Retorno:** `(SuccessResult, *Response, error)`. Devolve o indicador de sucesso (SuccessResult) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Success` | `bool` | Indica se a operação foi concluída com sucesso. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.WebhookSubscriptions.Delete(ctx, "whsub_ficticio123")
if err != nil {
	return err
}
fmt.Println(res.Success)
```

### WebhookSubscriptions.EventTypes

Lista os tipos de eventos disponíveis para assinar em webhooks da Composio.

**Quando usar:** Use antes de criar ou atualizar uma assinatura de webhook para consultar os nomes oficiais de eventos.

**Rota da API:** `GET /api/v3.1/webhook_subscriptions/event_types`

```go
func (s *WebhookSubscriptionsService) EventTypes(ctx context.Context) (WebhookEventTypesResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |

**Retorno:** `(WebhookEventTypesResponse, *Response, error)`. Devolve a lista de tipos de eventos suportados (WebhookEventTypesResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]WebhookEventTypesResponseItemsItem` | Registros retornados nesta página ou lista. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.WebhookSubscriptions.EventTypes(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### WebhookSubscriptions.Get

Consulta os detalhes de uma assinatura de webhook específica pelo identificador.

**Quando usar:** Use para inspecionar eventos habilitados, URL e versão do formato de uma assinatura.

**Rota da API:** `GET /api/v3.1/webhook_subscriptions/{id}`

```go
func (s *WebhookSubscriptionsService) Get(ctx context.Context, id string) (WebhookSubscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |

**Retorno:** `(WebhookSubscription, *Response, error)`. Devolve a assinatura completa (WebhookSubscription) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `EnabledEvents` | `[]string` | Lista de tipos de eventos habilitados na assinatura de webhook. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Secret` | `Secret` | Segredo criptográfico protegido em Secret. |
| `UpdatedAt` | `string` | Data e hora da última alteração do registro. |
| `Version` | `string` | Versão do esquema, toolkit ou configuração. |
| `WebhookURL` | `string` | URL HTTPS do seu servidor que receberá as entregas de webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
sub, _, err := client.WebhookSubscriptions.Get(ctx, "whsub_ficticio123")
if err != nil {
	return err
}
fmt.Println(sub.ID, sub.WebhookURL)
```

### WebhookSubscriptions.List

Lista uma página de assinaturas de webhook cadastradas na conta.

**Quando usar:** Use para conferir URLs configuradas, eventos habilitados e obter o ID de uma assinatura.

**Rota da API:** `GET /api/v3.1/webhook_subscriptions`

```go
func (s *WebhookSubscriptionsService) List(ctx context.Context, opts *WebhookSubListOptions) (Page[WebhookSubscription], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `opts.Limit` | `float64` | Não | Quantidade máxima de itens retornados por página. |
| `opts.Cursor` | `string` | Não | Token de paginação usado para buscar a próxima página. |

**Retorno:** `(Page[WebhookSubscription], *Response, error)`. Devolve uma página de assinaturas de webhook (Page[WebhookSubscription]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página ou lista. |
| `NextCursor` | `string` | Cursor para avançar para a página seguinte, vazio na última página. |
| `CurrentPage` | `int` | Número da página atual retornada. |
| `TotalItems` | `int` | Total geral de itens encontrados. |
| `TotalPages` | `int` | Total de páginas disponíveis na consulta. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
page, _, err := client.WebhookSubscriptions.List(ctx, &composio.WebhookSubListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### WebhookSubscriptions.RotateSecret

Rotaciona o segredo HMAC de uma assinatura de webhook. Atenção: exige atualizar COMPOSIO_WEBHOOK_SECRET no servidor receptor; o cabeçalho Standard Webhooks envia múltiplas assinaturas durante a transição. Nunca repete automaticamente.

**Quando usar:** Use para renovar periodicamente o segredo de validação dos webhooks.

**Rota da API:** `POST /api/v3.1/webhook_subscriptions/{id}/rotate_secret`

```go
func (s *WebhookSubscriptionsService) RotateSecret(ctx context.Context, id string) (WebhookRotateSecretResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |

**Retorno:** `(WebhookRotateSecretResponse, *Response, error)`. Devolve o novo segredo protegido em Secret (WebhookRotateSecretResponse) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Secret` | `Secret` | Segredo criptográfico protegido em Secret. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
res, _, err := client.WebhookSubscriptions.RotateSecret(ctx, "whsub_ficticio123")
if err != nil {
	return err
}
fmt.Println(res)
```

### WebhookSubscriptions.Update

Atualiza a URL ou a lista de eventos de uma assinatura de webhook existente. Não repete automaticamente.

**Quando usar:** Use ao migrar o servidor receptor ou alterar quais eventos o webhook deve entregar.

**Rota da API:** `PATCH /api/v3.1/webhook_subscriptions/{id}`

```go
func (s *WebhookSubscriptionsService) Update(ctx context.Context, id string, in WebhookSubUpdateRequest) (WebhookSubscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da chamada HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da API. |
| `in.EnabledEvents` | `[]string` | Sim | Lista de tipos de eventos habilitados na assinatura de webhook. |
| `in.Version` | `string` | Não | Versão do esquema, toolkit ou configuração. |
| `in.WebhookURL` | `string` | Sim | URL HTTPS do seu servidor que receberá as entregas de webhook. |

**Retorno:** `(WebhookSubscription, *Response, error)`. Devolve a assinatura atualizada (WebhookSubscription) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora de criação do registro. |
| `EnabledEvents` | `[]string` | Lista de tipos de eventos habilitados na assinatura de webhook. |
| `ID` | `string` | Identificador único do registro na Composio. |
| `Secret` | `Secret` | Segredo criptográfico protegido em Secret. |
| `UpdatedAt` | `string` | Data e hora da última alteração do registro. |
| `Version` | `string` | Versão do esquema, toolkit ou configuração. |
| `WebhookURL` | `string` | URL HTTPS do seu servidor que receberá as entregas de webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A Composio recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, slugs e JSON antes de repetir.
- `ErrUnauthorized`: Chave de API ausente, inválida ou revogada (HTTP 401). Verifique se a chave corresponde ao esquema exigido pela rota.
- `ErrForbidden`: A chave configurada não tem acesso a esta rota (HTTP 403). Confirme o uso de WithAPIKey, WithOrgAPIKey ou WithUserAPIKey.
- `ErrNotFound`: Recurso não encontrado (HTTP 404). Confira o identificador, nanoID ou slug informado.
- `ErrRateLimited`: Limite de taxa atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter.
- `ErrServer`: Falha interna temporária da Composio (HTTP 5xx). Leituras repetem conforme o retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita ou execução com HTTP 2xx, mas a resposta não pôde ser lida. Confira o estado antes de tentar de novo.

**Exemplo:**

```go
sub, _, err := client.WebhookSubscriptions.Update(ctx, "whsub_ficticio123", composio.WebhookSubUpdateRequest{
	WebhookURL:    "https://example.com/webhooks/composio-v2",
	EnabledEvents: []string{"composio.trigger.message"},
})
if err != nil {
	return err
}
fmt.Println(sub.ID)
```

