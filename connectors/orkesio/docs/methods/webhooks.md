# Webhooks (Orkesio SDK para Go)

Configuração, consulta, exclusão e reenvio de falhas tanto nos webhooks da caixa de entrada quanto no webhook global do servidor.

### Webhooks.AllFailures

Percorre automaticamente todas as páginas de falhas de entrega registradas para um webhook da caixa de entrada.

**Quando usar:** Use para inspecionar todas as falhas registradas de um webhook sem controlar paginação.

**Rota da API:** Iterador de paginação que chama repetidamente GET /webhooks/{webhook_id}/failures até esgotar os cursores.

```go
func (s *WebhooksService) AllFailures(ctx context.Context, webhookID string, opts ListOptions) iter.Seq2[WebhookFailure, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `webhookID` | `string` | Sim | Identificador do webhook consultado. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `iter.Seq2[WebhookFailure, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma WebhookFailure por vez.

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
for fail, err := range client.Webhooks.AllFailures(ctx, "wh_exemplo_001", orkesio.ListOptions{Limit: 20}) {
	if err != nil {
		return err
	}
	fmt.Println(fail.ID, fail.StatusCode)
}
```

### Webhooks.AllServerFailures

Percorre automaticamente todas as páginas de falhas do webhook global do servidor. Exige admintoken.

**Quando usar:** Use com admintoken para percorrer todas as falhas do webhook global do servidor.

**Rota da API:** Iterador de paginação que chama repetidamente GET /server/webhook/failures até esgotar os cursores.

```go
func (s *WebhooksService) AllServerFailures(ctx context.Context, opts ListOptions) iter.Seq2[WebhookFailure, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `iter.Seq2[WebhookFailure, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma WebhookFailure por vez.

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
for fail, err := range client.Webhooks.AllServerFailures(ctx, orkesio.ListOptions{Limit: 20}) {
	if err != nil {
		return err
	}
	fmt.Println(fail.ID, fail.StatusCode)
}
```

### Webhooks.Create

Cria um novo webhook na caixa de entrada ou atualiza um existente com a mesma URL. Em criação nova (HTTP 201), o segredo de assinatura em Secret vem visível apenas uma vez e deve ser guardado. Nunca é repetida automaticamente.

**Quando usar:** Use para registrar uma URL HTTPS que receberá eventos da caixa de entrada com assinatura Standard Webhooks.

**Rota da API:** `POST /webhooks` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) Create(ctx context.Context, params WebhookCreateParams) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `string` | Não | Rótulo legível do webhook. |
| `params.URL` | `string` | Sim | Endereço público HTTPS (recomendado) de destino. |
| `params.Events` | `[]EventType` | Não | Lista de tipos de evento assinados. |
| `params.Exclude` | `[]string` | Não | Categorias excluídas das entregas. |
| `params.URLAppend` | `*bool` | Não | Quando ligado, anexa o tipo do evento ao final da URL. |
| `params.Enabled` | `*bool` | Não | Ativa (true, padrão) ou pausa (false) o webhook. |
| `params.Retries` | `*int` | Não | Quantidade de novas tentativas em falha. |
| `params.Headers` | `map[string]string` | Não | Até 5 cabeçalhos HTTP personalizados. |

**Retorno:** `(Webhook, *Response, error)`. Devolve o objeto Webhook criado ou atualizado, incluindo Secret na criação.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do webhook. |
| `Format` | `string` | Formato do payload ("v2" para Orkesio ou "v1" para legado). |
| `Name` | `string` | Rótulo de exibição do webhook. |
| `URL` | `string` | Endereço público que recebe as entregas. |
| `Events` | `[]EventType` | Tipos de evento Orkesio assinados. |
| `V1Events` | `[]string` | Nomes de eventos legados v1 apenas para visualização. |
| `Exclude` | `[]string` | Categorias excluídas (prefira "sent_by_api" em vez de "out"). |
| `URLAppend` | `bool` | Indica se o nome do evento é anexado à URL. |
| `Enabled` | `bool` | Indica se o webhook está ativo. |
| `Retries` | `int` | Quantidade configurada de novas tentativas. |
| `Secret` | `Secret` | Segredo Standard Webhooks (whsec_...), visível apenas na criação e rotação. |
| `Headers` | `map[string]string` | Cabeçalhos personalizados (valores retornam mascarados como "***"). |
| `Health` | `*WebhookHealth` | Métricas de latência, falhas e desativação automática. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
wh, _, err := client.Webhooks.Create(ctx, orkesio.WebhookCreateParams{
	Name:   "Backend Pedidos",
	URL:    "https://api.example.com/webhooks/orkesio",
	Events: []orkesio.EventType{orkesio.EventMessageReceived},
})
if err != nil {
	return err
}
fmt.Println(wh.ID, wh.Enabled)
```

### Webhooks.Delete

Remove permanentemente um webhook da caixa de entrada. Ação irreversível: o destino deixa de receber eventos imediatamente. Nunca é repetida automaticamente.

**Quando usar:** Use para desligar e remover definitivamente um endpoint de webhook da caixa de entrada.

**Rota da API:** `DELETE /webhooks/{webhook_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) Delete(ctx context.Context, webhookID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `webhookID` | `string` | Sim | Identificador do webhook a excluir. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.Webhooks.Delete(ctx, "wh_exemplo_001"); err != nil {
	return err
}
```

### Webhooks.DeleteServer

Remove permanentemente o webhook global do servidor. Exige admintoken. Ação irreversível. Nunca é repetida automaticamente.

**Quando usar:** Use com admintoken para remover definitivamente o webhook global do servidor.

**Rota da API:** `DELETE /server/webhook` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) DeleteServer(ctx context.Context) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(*Response, error)`. Devolve os metadados da resposta HTTP e eventual erro.

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
if _, err := client.Webhooks.DeleteServer(ctx); err != nil {
	return err
}
```

### Webhooks.Get

Busca a configuração e as métricas de saúde de um webhook específico da caixa de entrada.

**Quando usar:** Use para verificar a URL, os eventos assinados e as métricas de latência e falhas de um webhook.

**Rota da API:** `GET /webhooks/{webhook_id}` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) Get(ctx context.Context, webhookID string) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `webhookID` | `string` | Sim | Identificador do webhook consultado. |

**Retorno:** `(Webhook, *Response, error)`. Devolve o objeto Webhook com URL, eventos assinados e saúde das entregas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do webhook. |
| `Format` | `string` | Formato do payload ("v2" para Orkesio ou "v1" para legado). |
| `Name` | `string` | Rótulo de exibição do webhook. |
| `URL` | `string` | Endereço público que recebe as entregas. |
| `Events` | `[]EventType` | Tipos de evento Orkesio assinados. |
| `V1Events` | `[]string` | Nomes de eventos legados v1 apenas para visualização. |
| `Exclude` | `[]string` | Categorias excluídas (prefira "sent_by_api" em vez de "out"). |
| `URLAppend` | `bool` | Indica se o nome do evento é anexado à URL. |
| `Enabled` | `bool` | Indica se o webhook está ativo. |
| `Retries` | `int` | Quantidade configurada de novas tentativas. |
| `Secret` | `Secret` | Segredo Standard Webhooks (whsec_...), visível apenas na criação e rotação. |
| `Headers` | `map[string]string` | Cabeçalhos personalizados (valores retornam mascarados como "***"). |
| `Health` | `*WebhookHealth` | Métricas de latência, falhas e desativação automática. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
wh, _, err := client.Webhooks.Get(ctx, "wh_exemplo_001")
if err != nil {
	return err
}
fmt.Println(wh.URL, wh.Enabled)
```

### Webhooks.GetServer

Consulta a configuração atual do webhook global do servidor. Exige admintoken.

**Quando usar:** Use com admintoken para consultar a configuração atual do webhook global do servidor.

**Rota da API:** `GET /server/webhook` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) GetServer(ctx context.Context) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(Webhook, *Response, error)`. Devolve o objeto Webhook global configurado no servidor.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do webhook. |
| `Format` | `string` | Formato do payload ("v2" para Orkesio ou "v1" para legado). |
| `Name` | `string` | Rótulo de exibição do webhook. |
| `URL` | `string` | Endereço público que recebe as entregas. |
| `Events` | `[]EventType` | Tipos de evento Orkesio assinados. |
| `V1Events` | `[]string` | Nomes de eventos legados v1 apenas para visualização. |
| `Exclude` | `[]string` | Categorias excluídas (prefira "sent_by_api" em vez de "out"). |
| `URLAppend` | `bool` | Indica se o nome do evento é anexado à URL. |
| `Enabled` | `bool` | Indica se o webhook está ativo. |
| `Retries` | `int` | Quantidade configurada de novas tentativas. |
| `Secret` | `Secret` | Segredo Standard Webhooks (whsec_...), visível apenas na criação e rotação. |
| `Headers` | `map[string]string` | Cabeçalhos personalizados (valores retornam mascarados como "***"). |
| `Health` | `*WebhookHealth` | Métricas de latência, falhas e desativação automática. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
wh, _, err := client.Webhooks.GetServer(ctx)
if err != nil {
	return err
}
fmt.Println(wh.URL, wh.Enabled)
```

### Webhooks.List

Lista todos os webhooks configurados na caixa de entrada.

**Quando usar:** Use para listar todos os webhooks cadastrados na caixa de entrada.

**Rota da API:** `GET /webhooks` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) List(ctx context.Context) ([]Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `([]Webhook, *Response, error)`. Devolve a lista de Webhook cadastrados e metadados da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do webhook. |
| `Format` | `string` | Formato do payload ("v2" para Orkesio ou "v1" para legado). |
| `Name` | `string` | Rótulo de exibição do webhook. |
| `URL` | `string` | Endereço público que recebe as entregas. |
| `Events` | `[]EventType` | Tipos de evento Orkesio assinados. |
| `V1Events` | `[]string` | Nomes de eventos legados v1 apenas para visualização. |
| `Exclude` | `[]string` | Categorias excluídas (prefira "sent_by_api" em vez de "out"). |
| `URLAppend` | `bool` | Indica se o nome do evento é anexado à URL. |
| `Enabled` | `bool` | Indica se o webhook está ativo. |
| `Retries` | `int` | Quantidade configurada de novas tentativas. |
| `Secret` | `Secret` | Segredo Standard Webhooks (whsec_...), visível apenas na criação e rotação. |
| `Headers` | `map[string]string` | Cabeçalhos personalizados (valores retornam mascarados como "***"). |
| `Health` | `*WebhookHealth` | Métricas de latência, falhas e desativação automática. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
list, _, err := client.Webhooks.List(ctx)
if err != nil {
	return err
}
fmt.Println(len(list))
```

### Webhooks.ListFailures

Lista uma página de entregas que falharam em um webhook específico da caixa de entrada.

**Quando usar:** Use para diagnosticar por que entregas recentes de um webhook da caixa falharam.

**Rota da API:** `GET /webhooks/{webhook_id}/failures` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) ListFailures(ctx context.Context, webhookID string, opts ListOptions) (Page[WebhookFailure], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `webhookID` | `string` | Sim | Identificador do webhook consultado. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `(Page[WebhookFailure], *Response, error)`. Devolve Page[WebhookFailure] com as falhas armazenadas e o cursor da próxima página.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `NextCursor` | `string` | Marcador para solicitar a próxima página, ou vazio quando acabou. |
| `Total` | `*int` | Total estimado de registros quando solicitado ou suportado pelo endpoint. |
| `TotalCapped` | `bool` | Indica se o valor de Total atingiu o teto de contagem do servidor. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.Webhooks.ListFailures(ctx, "wh_exemplo_001", orkesio.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Webhooks.ListServerFailures

Lista uma página de falhas de entrega do webhook global do servidor. Exige admintoken.

**Quando usar:** Use com admintoken para consultar uma página de falhas do webhook global do servidor.

**Rota da API:** `GET /server/webhook/failures` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) ListServerFailures(ctx context.Context, opts ListOptions) (Page[WebhookFailure], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Limit` | `int` | Não | Quantidade máxima de registros por página; zero usa o padrão do servidor. |
| `opts.Cursor` | `string` | Não | Marcador retornado em Page.NextCursor para pedir a página seguinte. |

**Retorno:** `(Page[WebhookFailure], *Response, error)`. Devolve Page[WebhookFailure] com as falhas do webhook global.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Registros retornados nesta página. |
| `NextCursor` | `string` | Marcador para solicitar a próxima página, ou vazio quando acabou. |
| `Total` | `*int` | Total estimado de registros quando solicitado ou suportado pelo endpoint. |
| `TotalCapped` | `bool` | Indica se o valor de Total atingiu o teto de contagem do servidor. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
page, _, err := client.Webhooks.ListServerFailures(ctx, orkesio.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Items))
```

### Webhooks.ResendFailures

Coloca novamente na fila as entregas que falharam em um webhook da caixa de entrada. Nunca é repetida automaticamente.

**Quando usar:** Use após corrigir uma indisponibilidade do seu servidor para reenviar eventos que falharam.

**Rota da API:** `POST /webhooks/resends` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) ResendFailures(ctx context.Context, params WebhookResendParams) (WebhookResendResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.WebhookID` | `string` | Sim | Identificador do webhook alvo. |

**Retorno:** `(WebhookResendResult, *Response, error)`. Devolve WebhookResendResult com a quantidade de entregas recolocadas na fila.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pending` | `int` | Quantidade de entregas com falha agendadas para reenvio. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Webhooks.ResendFailures(ctx, orkesio.WebhookResendParams{
	WebhookID: "wh_exemplo_001",
})
if err != nil {
	return err
}
fmt.Println(res.Pending)
```

### Webhooks.ResendServerFailures

Recoloca na fila as entregas que falharam no webhook global do servidor. Exige admintoken. Nunca é repetida automaticamente.

**Quando usar:** Use com admintoken para reenviar entregas que falharam no webhook global do servidor.

**Rota da API:** `POST /server/webhook/resends` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) ResendServerFailures(ctx context.Context) (WebhookResendResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(WebhookResendResult, *Response, error)`. Devolve WebhookResendResult com o total de entregas recolocadas na fila.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pending` | `int` | Quantidade de entregas com falha agendadas para reenvio. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Webhooks.ResendServerFailures(ctx)
if err != nil {
	return err
}
fmt.Println(res.Pending)
```

### Webhooks.SetServer

Cria ou atualiza o webhook global do servidor Orkesio. Exige admintoken. Se RotateSecret estiver ligado, o segredo anterior deixa de validar entregas imediatamente. Nunca é repetida automaticamente.

**Quando usar:** Use com admintoken para criar ou atualizar o webhook global que recebe eventos de todas as caixas.

**Rota da API:** `PATCH /server/webhook` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) SetServer(ctx context.Context, params ServerWebhookSetParams) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.Name` | `*string` | Não | Rótulo legível do webhook global. |
| `params.URL` | `*string` | Não | Endereço público de destino. |
| `params.Events` | `[]EventType` | Não | Lista de tipos de evento assinados. |
| `params.Exclude` | `[]string` | Não | Categorias excluídas das entregas. |
| `params.URLAppend` | `*bool` | Não | Quando ligado, anexa o tipo de evento ao final da URL. |
| `params.Enabled` | `*bool` | Não | Ativa ou pausa o webhook global. |
| `params.Retries` | `*int` | Não | Quantidade de tentativas em caso de falha. |
| `params.Headers` | `map[string]string` | Não | Cabeçalhos HTTP personalizados enviados nas entregas. |
| `params.RotateSecret` | `*bool` | Não | Quando ligado, rotaciona o segredo de assinatura. |

**Retorno:** `(Webhook, *Response, error)`. Devolve o objeto Webhook global atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do webhook. |
| `Format` | `string` | Formato do payload ("v2" para Orkesio ou "v1" para legado). |
| `Name` | `string` | Rótulo de exibição do webhook. |
| `URL` | `string` | Endereço público que recebe as entregas. |
| `Events` | `[]EventType` | Tipos de evento Orkesio assinados. |
| `V1Events` | `[]string` | Nomes de eventos legados v1 apenas para visualização. |
| `Exclude` | `[]string` | Categorias excluídas (prefira "sent_by_api" em vez de "out"). |
| `URLAppend` | `bool` | Indica se o nome do evento é anexado à URL. |
| `Enabled` | `bool` | Indica se o webhook está ativo. |
| `Retries` | `int` | Quantidade configurada de novas tentativas. |
| `Secret` | `Secret` | Segredo Standard Webhooks (whsec_...), visível apenas na criação e rotação. |
| `Headers` | `map[string]string` | Cabeçalhos personalizados (valores retornam mascarados como "***"). |
| `Health` | `*WebhookHealth` | Métricas de latência, falhas e desativação automática. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
url := "https://api.example.com/webhooks/global"
enabled := true
wh, _, err := client.Webhooks.SetServer(ctx, orkesio.ServerWebhookSetParams{
	URL:     &url,
	Enabled: &enabled,
	Events:  []orkesio.EventType{orkesio.EventInboxStatus},
})
if err != nil {
	return err
}
fmt.Println(wh.URL)
```

### Webhooks.Update

Atualiza a configuração de um webhook existente da caixa de entrada ou reativa um webhook desabilitado automaticamente. Se RotateSecret estiver ligado, o segredo anterior é invalidado imediatamente. Nunca é repetida automaticamente.

**Quando usar:** Use para editar URL, eventos assinados, reativar um webhook pausado ou rotacionar o segredo de assinatura.

**Rota da API:** `PATCH /webhooks` ([documentação oficial](https://orkesio.com/docs/))

```go
func (s *WebhooksService) Update(ctx context.Context, params WebhookUpdateParams) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `params.WebhookID` | `string` | Sim | Identificador do webhook a atualizar. |
| `params.Name` | `*string` | Não | Novo rótulo de exibição. |
| `params.URL` | `*string` | Não | Nova URL pública de destino. |
| `params.Events` | `[]EventType` | Não | Substitui a lista de eventos assinados. |
| `params.Exclude` | `[]string` | Não | Substitui a lista de categorias excluídas. |
| `params.URLAppend` | `*bool` | Não | Liga ou desliga o sufixo de evento na URL. |
| `params.Enabled` | `*bool` | Não | Ativa, pausa ou reativa um webhook desabilitado automaticamente. |
| `params.Retries` | `*int` | Não | Nova quantidade de tentativas. |
| `params.Headers` | `map[string]string` | Não | Substitui os cabeçalhos HTTP personalizados. |
| `params.RotateSecret` | `*bool` | Não | Quando ligado, gera um novo segredo Standard Webhooks. |

**Retorno:** `(Webhook, *Response, error)`. Devolve o objeto Webhook atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do webhook. |
| `Format` | `string` | Formato do payload ("v2" para Orkesio ou "v1" para legado). |
| `Name` | `string` | Rótulo de exibição do webhook. |
| `URL` | `string` | Endereço público que recebe as entregas. |
| `Events` | `[]EventType` | Tipos de evento Orkesio assinados. |
| `V1Events` | `[]string` | Nomes de eventos legados v1 apenas para visualização. |
| `Exclude` | `[]string` | Categorias excluídas (prefira "sent_by_api" em vez de "out"). |
| `URLAppend` | `bool` | Indica se o nome do evento é anexado à URL. |
| `Enabled` | `bool` | Indica se o webhook está ativo. |
| `Retries` | `int` | Quantidade configurada de novas tentativas. |
| `Secret` | `Secret` | Segredo Standard Webhooks (whsec_...), visível apenas na criação e rotação. |
| `Headers` | `map[string]string` | Cabeçalhos personalizados (valores retornam mascarados como "***"). |
| `Health` | `*WebhookHealth` | Métricas de latência, falhas e desativação automática. |
| `CreatedAt` | `string` | Data e hora em UTC de criação do webhook. |

**Erros para tratar:**

- `ErrBadRequest`: A API recusou os dados enviados (HTTP 400). Confira os campos obrigatórios, o formato dos identificadores e o campo Field do *APIError antes de tentar novamente.
- `ErrUnauthorized`: O token informado está ausente, vencido ou inválido (HTTP 401). Verifique ORKESIO_TOKEN, ORKESIO_ADMIN_TOKEN e o cabeçalho esperado pela rota.
- `ErrForbidden`: O token não tem permissão para esta operação ou para esta caixa de entrada (HTTP 403). Use um token com nível de acesso suficiente ou confira o inboxid configurado.
- `ErrNotFound`: O recurso informado não existe na conta ou na caixa de entrada (HTTP 404). Confirme o identificador antes de repetir a chamada.
- `ErrConflict`: A operação entrou em conflito com o estado atual do recurso (HTTP 409). Consulte o estado atual antes de tentar novamente.
- `ErrRateLimited`: O servidor limitou a frequência de chamadas (HTTP 429). Aguarde o tempo informado em APIError.RetryAfter ou RateLimit.Reset antes de enviar novas requisições.
- `ErrDisconnected`: A caixa de entrada está desconectada do WhatsApp (HTTP 503 com código disconnected). Consulte Inbox.Status e reconecte com Inbox.Connect antes de operar.
- `ErrNotImplemented`: O recurso não é suportado pelo canal desta caixa de entrada (HTTP 501). Evite repetir a chamada para este canal.
- `ErrServer`: O servidor da Orkesio retornou erro interno (HTTP 5xx). Leituras repetem sozinhas conforme a política de retry; em escritas, consulte o recurso antes de tentar de novo.
- `ErrWriteResponseUnreadable`: O servidor aceitou a escrita com status 2xx, mas a resposta veio corrompida ou acima do limite configurado. Não repita a escrita sem consultar o recurso primeiro para evitar duplicidade.

**Exemplo:**

```go
enabled := true
wh, _, err := client.Webhooks.Update(ctx, orkesio.WebhookUpdateParams{
	WebhookID: "wh_exemplo_001",
	Enabled:   &enabled,
})
if err != nil {
	return err
}
fmt.Println(wh.Enabled)
```

