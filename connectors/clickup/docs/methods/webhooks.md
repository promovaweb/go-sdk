# Webhooks (ClickUp SDK para Go)

Cria, lista, atualiza e remove webhooks configurados para receber eventos do workspace.

### Webhooks.Create

Cadastra um novo webhook no workspace para que o ClickUp envie avisos automáticos por HTTP sempre que os eventos escolhidos acontecerem.

**Quando usar:** Use ao conectar sua aplicação em tempo real para reagir a criação de tarefas, mudanças de status ou novos comentários.

**Rota da API:** `POST /v2/team/{team_id}/webhook`

```go
func (s *WebhooksService) Create(ctx context.Context, workspaceID string, req WebhooksCreateRequest) (WebhookResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |
| `req.Endpoint` | `string` | Não | Endereço HTTPS que receberá as requisições de evento. |
| `req.Events` | `[]string` | Não | Lista de nomes de eventos desejados, ou asterisco para assinar todos. |
| `req.SpaceID` | `*int64` | Não | Identificador numérico opcional de espaço para limitar os eventos recebidos. |
| `req.FolderID` | `*int64` | Não | Identificador numérico opcional de pasta para limitar os eventos recebidos. |
| `req.ListID` | `*int64` | Não | Identificador numérico opcional de lista para limitar os eventos recebidos. |
| `req.TaskID` | `*StringID` | Não | Identificador opcional de tarefa para receber eventos somente dela. |

**Retorno:** `(WebhookResponse, *Response, error)`. Retorna o identificador criado, os dados completos do webhook e o segredo usado para validar assinaturas, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador do webhook criado ou atualizado. |
| `Webhook` | `Webhook` | Dados completos da assinatura, incluindo o segredo protegido. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Webhooks.Create(ctx, "9010001", clickup.WebhooksCreateRequest{
	Endpoint: "https://app.example.com/webhook",
	Events:   []string{"taskCreated", "taskStatusUpdated"},
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.Webhook.Endpoint)
```

### Webhooks.Delete

Remove permanentemente um webhook cadastrado, interrompendo imediatamente o envio de eventos para aquele endereço. A exclusão não pode ser desfeita e não é repetida automaticamente.

**Quando usar:** Acione ao desativar uma integração antiga ou limpar endereços de teste que não devem mais receber chamadas.

**Rota da API:** `DELETE /v2/webhook/{webhook_id}`

```go
func (s *WebhooksService) Delete(ctx context.Context, webhookID string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `webhookID` | `string` | Sim | Identificador do webhook que será excluído. |

**Retorno:** `(*Response, error)`. Retorna os metadados da resposta HTTP confirmando a exclusão definitiva do webhook.

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
resp, err := client.Webhooks.Delete(ctx, "wh-881122")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Webhooks.List

Lista todos os webhooks registrados no workspace, incluindo endereço de destino, eventos assinados e estado de saúde de cada assinatura.

**Quando usar:** Consulte para auditar integrações ativas, verificar webhooks com falhas recentes ou evitar cadastros duplicados.

**Rota da API:** `GET /v2/team/{team_id}/webhook`

```go
func (s *WebhooksService) List(ctx context.Context, workspaceID string) (WebhooksListResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `workspaceID` | `string` | Sim | Identificador do workspace (Team) no ClickUp onde a operação será executada. |

**Retorno:** `(WebhooksListResponse, *Response, error)`. Retorna a lista de webhooks cadastrados no workspace com seus eventos e status de entrega, além da resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Webhooks` | `[]Webhook` | Relação de assinaturas de webhook cadastradas. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Webhooks.List(ctx, "9010001")
if err != nil {
	return err
}
fmt.Println(len(res.Webhooks))
```

### Webhooks.Update

Altera o endereço de destino, os eventos escutados ou o status ativo de um webhook já cadastrado.

**Quando usar:** Use ao migrar o servidor receptor para uma nova URL ou reativar um webhook pausado após manutenção.

**Rota da API:** `PUT /v2/webhook/{webhook_id}`

```go
func (s *WebhooksService) Update(ctx context.Context, webhookID string, req WebhooksUpdateRequest) (WebhookResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `webhookID` | `string` | Sim | Identificador do webhook que terá sua configuração alterada. |
| `req.Endpoint` | `string` | Não | Novo endereço HTTPS para entrega dos eventos. |
| `req.Events` | `string` | Não | Eventos configurados para a assinatura. |
| `req.Status` | `string` | Não | Nova situação do webhook, como ativo. |

**Retorno:** `(WebhookResponse, *Response, error)`. Retorna o webhook atualizado com as novas configurações aplicadas e a resposta HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `StringID` | Identificador do webhook criado ou atualizado. |
| `Webhook` | `Webhook` | Dados completos da assinatura, incluindo o segredo protegido. |

**Erros para tratar:**

- `ErrBadRequest`: O ClickUp recusou os dados enviados (HTTP 400). Revise os parâmetros obrigatórios, tipos de campo e códigos ECODE ou Message no APIError antes de tentar novamente.
- `ErrUnauthorized`: Token pessoal ou OAuth ausente, inválido ou expirado (HTTP 401). Verifique as credenciais configuradas ou renove o token OAuth antes de repetir.
- `ErrForbidden`: O token autenticado não tem permissão para acessar este workspace, espaço ou recurso (HTTP 403). Revise os escopos OAuth ou as permissões do usuário no ClickUp.
- `ErrNotFound`: O recurso informado não existe ou não está visível para o usuário autenticado (HTTP 404). Confirme o identificador da tarefa, lista, documento ou workspace.
- `ErrConflict`: Conflito com o estado atual do recurso no ClickUp (HTTP 409). Consulte o item remoto para decidir se deve atualizar em vez de recriar.
- `ErrRateLimited`: Limite de requisições da API do ClickUp atingido (HTTP 429). Aguarde o tempo indicado em RetryAfter ou RateLimit.Reset antes de fazer nova chamada.
- `ErrServer`: Falha interna nos servidores do ClickUp (HTTP 500 a 599). Para consultas, aguarde e tente de novo; para criações e alterações, verifique o estado remoto antes de repetir.
- `ErrResponseTooLarge`: A resposta ou o corpo do webhook excedeu o limite de bytes configurado. Aumente o limite em WithMaxResponseBytes ou WithMaxWebhookBytes se o volume for esperado.
- `ErrWriteResponseUnreadable`: O ClickUp aceitou a escrita com status 2xx, mas a resposta chegou vazia, truncada ou ilegível. Consulte o recurso no ClickUp antes de reenviar para evitar duplicidade.

**Exemplo:**

```go
res, _, err := client.Webhooks.Update(ctx, "wh-881122", clickup.WebhooksUpdateRequest{
	Endpoint: "https://app.example.com/webhook/v2",
	Events:   "*",
	Status:   "active",
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.Webhook.Endpoint)
```

