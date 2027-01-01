# Webhooks (Mautic SDK para Go)

Assinaturas de webhooks de saída do Mautic e consulta aos gatilhos disponíveis.

### Webhooks.All

Percorre todas as assinaturas de webhooks de saída cadastradas na instância.

**Quando usar:** Audite todas as URLs externas que recebem eventos do Mautic.

**Rota da API:** Iterador Go que pagina Webhooks.List automaticamente.

```go
func (s *WebhooksService) All(ctx context.Context, opts ListOptions) iter.Seq2[Webhook, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `iter.Seq2[Webhook, error]`. iter.Seq2[Webhook, error] entregando cada assinatura.

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
for wh, err := range client.Webhooks.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(wh.ID, wh.WebhookURL)
}
```

### Webhooks.BatchCreate

Cadastra várias assinaturas de webhooks de saída em uma chamada.

**Quando usar:** Configure simultaneamente múltiplos endpoints receptores em uma nova instância.

**Rota da API:** `POST /api/hooks/batch/new`

```go
func (s *WebhooksService) BatchCreate(ctx context.Context, items []WebhookInput) (BatchResult[Webhook], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do webhook alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da assinatura. |
| `items.Description` | `*string` | Não | Resumo da integração. |
| `items.WebhookURL` | `*string` | Não | URL pública HTTPS receptora. |
| `items.Secret` | `*Secret` | Não | Segredo HMAC-SHA256 protegido em Secret. |
| `items.EventsOrderbyDir` | `*string` | Não | Ordem de envio ("ASC" ou "DESC"). |
| `items.IsPublished` | `*bool` | Não | Ativa ou pausa as entregas. |
| `items.Triggers` | `[]string` | Não | Chaves de eventos a assinar. |
| `items.Category` | `*int` | Não | ID da categoria do webhook. |

**Retorno:** `(BatchResult[Webhook], *Response, error)`. BatchResult[Webhook] com os webhooks criados.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
n := "Sync CRM"
u := "https://app.example.com/webhooks/mautic"
res, _, err := client.Webhooks.BatchCreate(ctx, []mautic.WebhookInput{{Name: &n, WebhookURL: &u, Triggers: []string{"mautic.lead_post_save_new"}}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Webhooks.BatchDelete

Apaga definitivamente as assinaturas de webhook listadas em ids.

**Quando usar:** Desconecte em lote receptores desativados.

**Rota da API:** `DELETE /api/hooks/batch/delete`

```go
func (s *WebhooksService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Webhook], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos webhooks a apagar. |

**Retorno:** `(BatchResult[Webhook], *Response, error)`. BatchResult[Webhook] confirmando as remoções.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
res, _, err := client.Webhooks.BatchDelete(ctx, []int{5, 6})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Webhooks.BatchReplace

Substitui inteiramente várias assinaturas de webhook via PUT.

**Quando usar:** Reenvie URL, segredo HMAC e lista de gatilhos completos de múltiplos webhooks.

**Rota da API:** `PUT /api/hooks/batch/edit`

```go
func (s *WebhooksService) BatchReplace(ctx context.Context, items []WebhookInput) (BatchResult[Webhook], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do webhook alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da assinatura. |
| `items.Description` | `*string` | Não | Resumo da integração. |
| `items.WebhookURL` | `*string` | Não | URL pública HTTPS receptora. |
| `items.Secret` | `*Secret` | Não | Segredo HMAC-SHA256 protegido em Secret. |
| `items.EventsOrderbyDir` | `*string` | Não | Ordem de envio ("ASC" ou "DESC"). |
| `items.IsPublished` | `*bool` | Não | Ativa ou pausa as entregas. |
| `items.Triggers` | `[]string` | Não | Chaves de eventos a assinar. |
| `items.Category` | `*int` | Não | ID da categoria do webhook. |

**Retorno:** `(BatchResult[Webhook], *Response, error)`. BatchResult[Webhook] após PUT.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 5
u := "https://app.example.com/webhooks/v2"
res, _, err := client.Webhooks.BatchReplace(ctx, []mautic.WebhookInput{{ID: &id, WebhookURL: &u}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Webhooks.BatchUpdate

Altera parcialmente múltiplas assinaturas de webhook via PATCH.

**Quando usar:** Pause ou atualize URLs de vários webhooks mantendo segredos e gatilhos.

**Rota da API:** `PATCH /api/hooks/batch/edit`

```go
func (s *WebhooksService) BatchUpdate(ctx context.Context, items []WebhookInput) (BatchResult[Webhook], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do webhook alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da assinatura. |
| `items.Description` | `*string` | Não | Resumo da integração. |
| `items.WebhookURL` | `*string` | Não | URL pública HTTPS receptora. |
| `items.Secret` | `*Secret` | Não | Segredo HMAC-SHA256 protegido em Secret. |
| `items.EventsOrderbyDir` | `*string` | Não | Ordem de envio ("ASC" ou "DESC"). |
| `items.IsPublished` | `*bool` | Não | Ativa ou pausa as entregas. |
| `items.Triggers` | `[]string` | Não | Chaves de eventos a assinar. |
| `items.Category` | `*int` | Não | ID da categoria do webhook. |

**Retorno:** `(BatchResult[Webhook], *Response, error)`. BatchResult[Webhook] modificado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Entidades retornadas para os itens processados. |
| `StatusCodes` | `[]int` | Códigos HTTP individuais devolvidos para cada item. |
| `Errors` | `[]BatchItemError` | Lista de falhas individuais preservando erros parciais. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
id := 5
pub := false
res, _, err := client.Webhooks.BatchUpdate(ctx, []mautic.WebhookInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Webhooks.Create

Cria uma nova assinatura de webhook de saída com URL destino, gatilhos e segredo HMAC em Secret.

**Quando usar:** Integre eventos do Mautic em tempo real com o seu backend.

**Rota da API:** `POST /api/hooks/new`

```go
func (s *WebhooksService) Create(ctx context.Context, in WebhookInput) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do webhook alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da assinatura. |
| `in.Description` | `*string` | Não | Resumo da integração. |
| `in.WebhookURL` | `*string` | Não | URL pública HTTPS receptora. |
| `in.Secret` | `*Secret` | Não | Segredo HMAC-SHA256 protegido em Secret. |
| `in.EventsOrderbyDir` | `*string` | Não | Ordem de envio ("ASC" ou "DESC"). |
| `in.IsPublished` | `*bool` | Não | Ativa ou pausa as entregas. |
| `in.Triggers` | `[]string` | Não | Chaves de eventos a assinar. |
| `in.Category` | `*int` | Não | ID da categoria do webhook. |

**Retorno:** `(Webhook, *Response, error)`. Webhook criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do webhook. |
| `Name` | `string` | Nome interno da assinatura. |
| `Description` | `string` | Observação sobre o destino integrado. |
| `WebhookURL` | `string` | Endpoint HTTPS que recebe os POSTs do Mautic. |
| `Secret` | `Secret` | Chave secreta HMAC-SHA256 encapsulada em Secret. |
| `EventsOrderbyDir` | `string` | Ordem de entrega dos eventos ("ASC" ou "DESC"). |
| `IsPublished` | `bool` | Indica se o webhook está enviando eventos. |
| `Triggers` | `[]string` | Lista de chaves de eventos assinados. |
| `Category` | `*CategorySummary` | Categoria do webhook, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da assinatura. |
| `DateModified` | `Timestamp` | Data da última atualização da assinatura. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
n := "Eventos Leads"
u := "https://app.example.com/webhooks/mautic"
sec := mautic.NewSecret("segredo-hmac-exemplo")
wh, _, err := client.Webhooks.Create(ctx, mautic.WebhookInput{
	Name:       &n,
	WebhookURL: &u,
	Secret:     &sec,
	Triggers:   []string{"mautic.lead_post_save_new", "mautic.form_on_submit"},
})
if err != nil {
	return err
}
fmt.Println(wh.ID)
```

### Webhooks.Delete

Remove permanentemente uma assinatura de webhook pelo ID.

**Quando usar:** Interrompa definitivamente as entregas para um endpoint externo.

**Rota da API:** `DELETE /api/hooks/{id}/delete`

```go
func (s *WebhooksService) Delete(ctx context.Context, id int) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do webhook. |

**Retorno:** `(Webhook, *Response, error)`. Webhook removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do webhook. |
| `Name` | `string` | Nome interno da assinatura. |
| `Description` | `string` | Observação sobre o destino integrado. |
| `WebhookURL` | `string` | Endpoint HTTPS que recebe os POSTs do Mautic. |
| `Secret` | `Secret` | Chave secreta HMAC-SHA256 encapsulada em Secret. |
| `EventsOrderbyDir` | `string` | Ordem de entrega dos eventos ("ASC" ou "DESC"). |
| `IsPublished` | `bool` | Indica se o webhook está enviando eventos. |
| `Triggers` | `[]string` | Lista de chaves de eventos assinados. |
| `Category` | `*CategorySummary` | Categoria do webhook, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da assinatura. |
| `DateModified` | `Timestamp` | Data da última atualização da assinatura. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
wh, _, err := client.Webhooks.Delete(ctx, 5)
if err != nil {
	return err
}
fmt.Println(wh.Name)
```

### Webhooks.Get

Consulta URL destino, gatilhos assinados, ordenação e status de um webhook (o segredo fica protegido em Secret).

**Quando usar:** Verifique quais eventos uma assinatura está escutando.

**Rota da API:** `GET /api/hooks/{id}`

```go
func (s *WebhooksService) Get(ctx context.Context, id int) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do webhook. |

**Retorno:** `(Webhook, *Response, error)`. Webhook encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do webhook. |
| `Name` | `string` | Nome interno da assinatura. |
| `Description` | `string` | Observação sobre o destino integrado. |
| `WebhookURL` | `string` | Endpoint HTTPS que recebe os POSTs do Mautic. |
| `Secret` | `Secret` | Chave secreta HMAC-SHA256 encapsulada em Secret. |
| `EventsOrderbyDir` | `string` | Ordem de entrega dos eventos ("ASC" ou "DESC"). |
| `IsPublished` | `bool` | Indica se o webhook está enviando eventos. |
| `Triggers` | `[]string` | Lista de chaves de eventos assinados. |
| `Category` | `*CategorySummary` | Categoria do webhook, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da assinatura. |
| `DateModified` | `Timestamp` | Data da última atualização da assinatura. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
wh, _, err := client.Webhooks.Get(ctx, 5)
if err != nil {
	return err
}
fmt.Println(wh.WebhookURL, len(wh.Triggers))
```

### Webhooks.List

Lista uma página de assinaturas de webhook configuradas na instância.

**Quando usar:** Consulte webhooks ativos com paginação manual.

**Rota da API:** `GET /api/hooks`

```go
func (s *WebhooksService) List(ctx context.Context, opts ListOptions) (Page[Webhook], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `opts.Search` | `string` | Não | Expressão de busca do Mautic (ex.: "email:ana@example.com" ou "tag:cliente"). |
| `opts.Start` | `int` | Não | Deslocamento inicial baseado em zero para a página. |
| `opts.Limit` | `int` | Não | Máximo de itens retornados por página (zero usa o padrão do servidor). |
| `opts.OrderBy` | `string` | Não | Coluna usada para ordenação (ex.: "date_modified"). |
| `opts.OrderByDir` | `string` | Não | Sentido da ordenação (OrderAsc ou OrderDesc). |
| `opts.PublishedOnly` | `*bool` | Não | Quando true, retorna apenas registros publicados. |
| `opts.Minimal` | `*bool` | Não | Quando true, solicita representação compacta dos registros. |
| `opts.Extra` | `url.Values` | Não | Parâmetros de query adicionais específicos de determinada rota. |

**Retorno:** `(Page[Webhook], *Response, error)`. Page[Webhook] da consulta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Total` | `int` | Quantidade total de registros que correspondem à consulta. |
| `Items` | `[]T` | Slice de entidades retornadas nesta página em ordem determinística. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
page, _, err := client.Webhooks.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Webhooks.Replace

Sobrescreve totalmente uma assinatura de webhook via PUT (campos omitidos são limpos e IDs inexistentes criam novo registro).

**Quando usar:** Use apenas quando reenviar todos os atributos; prefira Webhooks.Update para trocar apenas a URL ou gatilhos.

**Rota da API:** `PUT /api/hooks/{id}/edit`

```go
func (s *WebhooksService) Replace(ctx context.Context, id int, in WebhookInput) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do webhook. |
| `in.ID` | `*int` | Não | ID do webhook alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da assinatura. |
| `in.Description` | `*string` | Não | Resumo da integração. |
| `in.WebhookURL` | `*string` | Não | URL pública HTTPS receptora. |
| `in.Secret` | `*Secret` | Não | Segredo HMAC-SHA256 protegido em Secret. |
| `in.EventsOrderbyDir` | `*string` | Não | Ordem de envio ("ASC" ou "DESC"). |
| `in.IsPublished` | `*bool` | Não | Ativa ou pausa as entregas. |
| `in.Triggers` | `[]string` | Não | Chaves de eventos a assinar. |
| `in.Category` | `*int` | Não | ID da categoria do webhook. |

**Retorno:** `(Webhook, *Response, error)`. Webhook gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do webhook. |
| `Name` | `string` | Nome interno da assinatura. |
| `Description` | `string` | Observação sobre o destino integrado. |
| `WebhookURL` | `string` | Endpoint HTTPS que recebe os POSTs do Mautic. |
| `Secret` | `Secret` | Chave secreta HMAC-SHA256 encapsulada em Secret. |
| `EventsOrderbyDir` | `string` | Ordem de entrega dos eventos ("ASC" ou "DESC"). |
| `IsPublished` | `bool` | Indica se o webhook está enviando eventos. |
| `Triggers` | `[]string` | Lista de chaves de eventos assinados. |
| `Category` | `*CategorySummary` | Categoria do webhook, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da assinatura. |
| `DateModified` | `Timestamp` | Data da última atualização da assinatura. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
n := "Eventos Leads v2"
u := "https://app.example.com/webhooks/v2"
wh, _, err := client.Webhooks.Replace(ctx, 5, mautic.WebhookInput{Name: &n, WebhookURL: &u})
if err != nil {
	return err
}
fmt.Println(wh.WebhookURL)
```

### Webhooks.Triggers

Lista todos os gatilhos de eventos de webhook disponíveis na instância Mautic.

**Quando usar:** Descubra as chaves válidas (incluindo eventos de plugins) para preencher WebhookInput.Triggers.

**Rota da API:** `GET /api/hooks/triggers`

```go
func (s *WebhooksService) Triggers(ctx context.Context) (WebhookTriggersResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |

**Retorno:** `(WebhookTriggersResponse, *Response, error)`. WebhookTriggersResponse com o mapa bruto de gatilhos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Triggers` | `json.RawMessage` | Mapa JSON bruto com chaves de gatilhos e metadados. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
res, _, err := client.Webhooks.Triggers(ctx)
if err != nil {
	return err
}
fmt.Println(len(res.Triggers))
```

### Webhooks.Update

Edita parcialmente URL destino, gatilhos, segredo ou status de um webhook via PATCH.

**Quando usar:** Rotacione o segredo HMAC ou adicione novos gatilhos preservando o restante.

**Rota da API:** `PATCH /api/hooks/{id}/edit`

```go
func (s *WebhooksService) Update(ctx context.Context, id int, in WebhookInput) (Webhook, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do webhook. |
| `in.ID` | `*int` | Não | ID do webhook alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da assinatura. |
| `in.Description` | `*string` | Não | Resumo da integração. |
| `in.WebhookURL` | `*string` | Não | URL pública HTTPS receptora. |
| `in.Secret` | `*Secret` | Não | Segredo HMAC-SHA256 protegido em Secret. |
| `in.EventsOrderbyDir` | `*string` | Não | Ordem de envio ("ASC" ou "DESC"). |
| `in.IsPublished` | `*bool` | Não | Ativa ou pausa as entregas. |
| `in.Triggers` | `[]string` | Não | Chaves de eventos a assinar. |
| `in.Category` | `*int` | Não | ID da categoria do webhook. |

**Retorno:** `(Webhook, *Response, error)`. Webhook atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do webhook. |
| `Name` | `string` | Nome interno da assinatura. |
| `Description` | `string` | Observação sobre o destino integrado. |
| `WebhookURL` | `string` | Endpoint HTTPS que recebe os POSTs do Mautic. |
| `Secret` | `Secret` | Chave secreta HMAC-SHA256 encapsulada em Secret. |
| `EventsOrderbyDir` | `string` | Ordem de entrega dos eventos ("ASC" ou "DESC"). |
| `IsPublished` | `bool` | Indica se o webhook está enviando eventos. |
| `Triggers` | `[]string` | Lista de chaves de eventos assinados. |
| `Category` | `*CategorySummary` | Categoria do webhook, se definida. |
| `DateAdded` | `Timestamp` | Data de criação da assinatura. |
| `DateModified` | `Timestamp` | Data da última atualização da assinatura. |

**Erros para tratar:**

- `ErrBadRequest`: A instância Mautic rejeitou os dados enviados (HTTP 400). Verifique campos obrigatórios, aliases e formato de datas antes de reenviar.
- `ErrUnauthorized`: As credenciais Basic, Bearer ou OAuth 2.0 foram recusadas ou venceram (HTTP 401). Renove o token ou confira as variáveis MAUTIC_* configuradas.
- `ErrForbidden`: O usuário ou aplicativo OAuth não tem permissão no papel do Mautic para esta ação (HTTP 403). Ajuste as permissões do papel em Roles.
- `ErrNotFound`: O registro, arquivo, tema ou rota informado não existe na instância (HTTP 404). Confirme o ID e se a versão do Mautic oferece este recurso.
- `ErrConflict`: Houve conflito de unicidade ou estado na instância Mautic (HTTP 409). Consulte o registro existente antes de repetir a alteração.
- `ErrRateLimited`: O servidor ou proxy da instância limitou a frequência de chamadas (HTTP 429). Aguarde APIError.RetryAfter ou APIError.RateLimit.Reset antes de continuar.
- `ErrServer`: A instância Mautic retornou falha interna (HTTP 5xx). Leituras repetem sozinhas; em criações, edições ou disparos, confira o estado no painel antes de tentar novamente.
- `ErrAcceptedWriteResponse`: O Mautic aceitou a escrita ou envio com HTTP 2xx, mas a resposta veio ilegível ou com erro embutido. Verifique o estado real na instância antes de reenviar para não duplicar disparos ou registros.

**Exemplo:**

```go
pub := true
wh, _, err := client.Webhooks.Update(ctx, 5, mautic.WebhookInput{IsPublished: &pub})
if err != nil {
	return err
}
fmt.Println(wh.IsPublished)
```

