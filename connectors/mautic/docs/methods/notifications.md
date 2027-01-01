# Notifications (Mautic SDK para Go)

Notificações push web e mobile configuradas no Mautic.

### Notifications.All

Itera por todas as notificações push web e mobile cadastradas na instância.

**Quando usar:** Liste todos os templates de push sem paginar manualmente.

**Rota da API:** Iterador Go que pagina Notifications.List automaticamente.

```go
func (s *NotificationsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Notification, error]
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

**Retorno:** `iter.Seq2[Notification, error]`. iter.Seq2[Notification, error] entregando cada notificação.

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
for notif, err := range client.Notifications.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(notif.ID, notif.Heading)
}
```

### Notifications.BatchCreate

Cadastra várias notificações push em uma única chamada.

**Quando usar:** Crie em lote alertas push para campanhas promocionais ou de retenção.

**Rota da API:** `POST /api/notifications/batch/new`

```go
func (s *NotificationsService) BatchCreate(ctx context.Context, items []NotificationInput) (BatchResult[Notification], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da notificação alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno da notificação. |
| `items.Heading` | `*string` | Não | Título exibido ao destinatário. |
| `items.Message` | `*string` | Não | Texto principal do alerta. |
| `items.URL` | `*string` | Não | Link aberto no clique. |
| `items.Button` | `*string` | Não | Texto do botão opcional. |
| `items.NotificationType` | `*string` | Não | Define "template" ou "list". |
| `items.IsPublished` | `*bool` | Não | Publica ou pausa a notificação. |
| `items.Category` | `*int` | Não | ID da categoria da notificação. |

**Retorno:** `(BatchResult[Notification], *Response, error)`. BatchResult[Notification] com os itens criados.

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
n := "Alerta Carrinho"
h := "Esqueceu algo?"
res, _, err := client.Notifications.BatchCreate(ctx, []mautic.NotificationInput{{Name: &n, Heading: &h}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Notifications.BatchDelete

Remove permanentemente as notificações push listadas em ids.

**Quando usar:** Elimine notificações push antigas em lote.

**Rota da API:** `DELETE /api/notifications/batch/delete`

```go
func (s *NotificationsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Notification], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs das notificações a apagar. |

**Retorno:** `(BatchResult[Notification], *Response, error)`. BatchResult[Notification] confirmando as exclusões.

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
res, _, err := client.Notifications.BatchDelete(ctx, []int{90, 91})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Notifications.BatchReplace

Substitui integralmente várias notificações push via PUT.

**Quando usar:** Reenvie título, corpo e URL completos de múltiplas notificações.

**Rota da API:** `PUT /api/notifications/batch/edit`

```go
func (s *NotificationsService) BatchReplace(ctx context.Context, items []NotificationInput) (BatchResult[Notification], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da notificação alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno da notificação. |
| `items.Heading` | `*string` | Não | Título exibido ao destinatário. |
| `items.Message` | `*string` | Não | Texto principal do alerta. |
| `items.URL` | `*string` | Não | Link aberto no clique. |
| `items.Button` | `*string` | Não | Texto do botão opcional. |
| `items.NotificationType` | `*string` | Não | Define "template" ou "list". |
| `items.IsPublished` | `*bool` | Não | Publica ou pausa a notificação. |
| `items.Category` | `*int` | Não | ID da categoria da notificação. |

**Retorno:** `(BatchResult[Notification], *Response, error)`. BatchResult[Notification] atualizado.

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
id := 90
h := "Nova oferta disponível"
res, _, err := client.Notifications.BatchReplace(ctx, []mautic.NotificationInput{{ID: &id, Heading: &h}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Notifications.BatchUpdate

Atualiza parcialmente múltiplas notificações push via PATCH.

**Quando usar:** Despublique ou ajuste links de destino em lote.

**Rota da API:** `PATCH /api/notifications/batch/edit`

```go
func (s *NotificationsService) BatchUpdate(ctx context.Context, items []NotificationInput) (BatchResult[Notification], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da notificação alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno da notificação. |
| `items.Heading` | `*string` | Não | Título exibido ao destinatário. |
| `items.Message` | `*string` | Não | Texto principal do alerta. |
| `items.URL` | `*string` | Não | Link aberto no clique. |
| `items.Button` | `*string` | Não | Texto do botão opcional. |
| `items.NotificationType` | `*string` | Não | Define "template" ou "list". |
| `items.IsPublished` | `*bool` | Não | Publica ou pausa a notificação. |
| `items.Category` | `*int` | Não | ID da categoria da notificação. |

**Retorno:** `(BatchResult[Notification], *Response, error)`. BatchResult[Notification] modificado.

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
id := 90
pub := false
res, _, err := client.Notifications.BatchUpdate(ctx, []mautic.NotificationInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Notifications.Create

Cria uma nova notificação push web ou mobile com título, mensagem e URL de destino.

**Quando usar:** Cadastre um push para disparo em campanha ou lista.

**Rota da API:** `POST /api/notifications/new`

```go
func (s *NotificationsService) Create(ctx context.Context, in NotificationInput) (Notification, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID da notificação alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno da notificação. |
| `in.Heading` | `*string` | Não | Título exibido ao destinatário. |
| `in.Message` | `*string` | Não | Texto principal do alerta. |
| `in.URL` | `*string` | Não | Link aberto no clique. |
| `in.Button` | `*string` | Não | Texto do botão opcional. |
| `in.NotificationType` | `*string` | Não | Define "template" ou "list". |
| `in.IsPublished` | `*bool` | Não | Publica ou pausa a notificação. |
| `in.Category` | `*int` | Não | ID da categoria da notificação. |

**Retorno:** `(Notification, *Response, error)`. Notification criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da notificação push. |
| `Name` | `string` | Nome interno na biblioteca de notificações. |
| `Heading` | `string` | Título principal exibido no alerta push. |
| `Message` | `string` | Corpo textual da notificação. |
| `URL` | `string` | Endereço aberto quando o usuário clica no alerta. |
| `Button` | `string` | Rótulo opcional do botão de ação. |
| `NotificationType` | `string` | Modalidade "template" ou "list". |
| `IsPublished` | `bool` | Indica se a notificação pode ser disparada. |
| `SentCount` | `FlexInt` | Quantidade de envios realizados. |
| `ReadCount` | `FlexInt` | Quantidade de cliques ou leituras registradas. |
| `Category` | `*CategorySummary` | Categoria da notificação, se houver. |
| `DateAdded` | `Timestamp` | Data de criação da notificação. |
| `DateModified` | `Timestamp` | Data da última edição da notificação. |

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
n := "Lançamento"
h := "Novidade no ar"
m := "Confira os recursos da nova versão."
notif, _, err := client.Notifications.Create(ctx, mautic.NotificationInput{Name: &n, Heading: &h, Message: &m})
if err != nil {
	return err
}
fmt.Println(notif.ID)
```

### Notifications.Delete

Exclui definitivamente uma notificação push pelo ID.

**Quando usar:** Apague uma notificação que não será mais utilizada.

**Rota da API:** `DELETE /api/notifications/{id}/delete`

```go
func (s *NotificationsService) Delete(ctx context.Context, id int) (Notification, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da notificação. |

**Retorno:** `(Notification, *Response, error)`. Notification removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da notificação push. |
| `Name` | `string` | Nome interno na biblioteca de notificações. |
| `Heading` | `string` | Título principal exibido no alerta push. |
| `Message` | `string` | Corpo textual da notificação. |
| `URL` | `string` | Endereço aberto quando o usuário clica no alerta. |
| `Button` | `string` | Rótulo opcional do botão de ação. |
| `NotificationType` | `string` | Modalidade "template" ou "list". |
| `IsPublished` | `bool` | Indica se a notificação pode ser disparada. |
| `SentCount` | `FlexInt` | Quantidade de envios realizados. |
| `ReadCount` | `FlexInt` | Quantidade de cliques ou leituras registradas. |
| `Category` | `*CategorySummary` | Categoria da notificação, se houver. |
| `DateAdded` | `Timestamp` | Data de criação da notificação. |
| `DateModified` | `Timestamp` | Data da última edição da notificação. |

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
notif, _, err := client.Notifications.Delete(ctx, 90)
if err != nil {
	return err
}
fmt.Println(notif.Heading)
```

### Notifications.Get

Consulta título, mensagem, URL e contadores de envio e leitura de uma notificação push.

**Quando usar:** Verifique a performance (SentCount/ReadCount) de uma notificação específica.

**Rota da API:** `GET /api/notifications/{id}`

```go
func (s *NotificationsService) Get(ctx context.Context, id int) (Notification, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da notificação. |

**Retorno:** `(Notification, *Response, error)`. Notification encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da notificação push. |
| `Name` | `string` | Nome interno na biblioteca de notificações. |
| `Heading` | `string` | Título principal exibido no alerta push. |
| `Message` | `string` | Corpo textual da notificação. |
| `URL` | `string` | Endereço aberto quando o usuário clica no alerta. |
| `Button` | `string` | Rótulo opcional do botão de ação. |
| `NotificationType` | `string` | Modalidade "template" ou "list". |
| `IsPublished` | `bool` | Indica se a notificação pode ser disparada. |
| `SentCount` | `FlexInt` | Quantidade de envios realizados. |
| `ReadCount` | `FlexInt` | Quantidade de cliques ou leituras registradas. |
| `Category` | `*CategorySummary` | Categoria da notificação, se houver. |
| `DateAdded` | `Timestamp` | Data de criação da notificação. |
| `DateModified` | `Timestamp` | Data da última edição da notificação. |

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
notif, _, err := client.Notifications.Get(ctx, 90)
if err != nil {
	return err
}
fmt.Println(notif.Heading, notif.SentCount)
```

### Notifications.List

Lista uma página de notificações push cadastradas na instância.

**Quando usar:** Consulte notificações com busca e paginação manual.

**Rota da API:** `GET /api/notifications`

```go
func (s *NotificationsService) List(ctx context.Context, opts ListOptions) (Page[Notification], *Response, error)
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

**Retorno:** `(Page[Notification], *Response, error)`. Page[Notification] da consulta.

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
page, _, err := client.Notifications.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Notifications.Replace

Sobrescreve totalmente uma notificação push via PUT.

**Quando usar:** Reescreva cabeçalho, corpo, botão e URL da notificação de uma vez.

**Rota da API:** `PUT /api/notifications/{id}/edit`

```go
func (s *NotificationsService) Replace(ctx context.Context, id int, in NotificationInput) (Notification, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da notificação. |
| `in.ID` | `*int` | Não | ID da notificação alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno da notificação. |
| `in.Heading` | `*string` | Não | Título exibido ao destinatário. |
| `in.Message` | `*string` | Não | Texto principal do alerta. |
| `in.URL` | `*string` | Não | Link aberto no clique. |
| `in.Button` | `*string` | Não | Texto do botão opcional. |
| `in.NotificationType` | `*string` | Não | Define "template" ou "list". |
| `in.IsPublished` | `*bool` | Não | Publica ou pausa a notificação. |
| `in.Category` | `*int` | Não | ID da categoria da notificação. |

**Retorno:** `(Notification, *Response, error)`. Notification gravada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da notificação push. |
| `Name` | `string` | Nome interno na biblioteca de notificações. |
| `Heading` | `string` | Título principal exibido no alerta push. |
| `Message` | `string` | Corpo textual da notificação. |
| `URL` | `string` | Endereço aberto quando o usuário clica no alerta. |
| `Button` | `string` | Rótulo opcional do botão de ação. |
| `NotificationType` | `string` | Modalidade "template" ou "list". |
| `IsPublished` | `bool` | Indica se a notificação pode ser disparada. |
| `SentCount` | `FlexInt` | Quantidade de envios realizados. |
| `ReadCount` | `FlexInt` | Quantidade de cliques ou leituras registradas. |
| `Category` | `*CategorySummary` | Categoria da notificação, se houver. |
| `DateAdded` | `Timestamp` | Data de criação da notificação. |
| `DateModified` | `Timestamp` | Data da última edição da notificação. |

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
h := "Última chance"
m := "Inscrições encerram hoje."
notif, _, err := client.Notifications.Replace(ctx, 90, mautic.NotificationInput{Heading: &h, Message: &m})
if err != nil {
	return err
}
fmt.Println(notif.Heading)
```

### Notifications.Update

Edita parcialmente uma notificação push via PATCH.

**Quando usar:** Ajuste o texto do botão ou a URL sem alterar os demais campos.

**Rota da API:** `PATCH /api/notifications/{id}/edit`

```go
func (s *NotificationsService) Update(ctx context.Context, id int, in NotificationInput) (Notification, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da notificação. |
| `in.ID` | `*int` | Não | ID da notificação alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno da notificação. |
| `in.Heading` | `*string` | Não | Título exibido ao destinatário. |
| `in.Message` | `*string` | Não | Texto principal do alerta. |
| `in.URL` | `*string` | Não | Link aberto no clique. |
| `in.Button` | `*string` | Não | Texto do botão opcional. |
| `in.NotificationType` | `*string` | Não | Define "template" ou "list". |
| `in.IsPublished` | `*bool` | Não | Publica ou pausa a notificação. |
| `in.Category` | `*int` | Não | ID da categoria da notificação. |

**Retorno:** `(Notification, *Response, error)`. Notification atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da notificação push. |
| `Name` | `string` | Nome interno na biblioteca de notificações. |
| `Heading` | `string` | Título principal exibido no alerta push. |
| `Message` | `string` | Corpo textual da notificação. |
| `URL` | `string` | Endereço aberto quando o usuário clica no alerta. |
| `Button` | `string` | Rótulo opcional do botão de ação. |
| `NotificationType` | `string` | Modalidade "template" ou "list". |
| `IsPublished` | `bool` | Indica se a notificação pode ser disparada. |
| `SentCount` | `FlexInt` | Quantidade de envios realizados. |
| `ReadCount` | `FlexInt` | Quantidade de cliques ou leituras registradas. |
| `Category` | `*CategorySummary` | Categoria da notificação, se houver. |
| `DateAdded` | `Timestamp` | Data de criação da notificação. |
| `DateModified` | `Timestamp` | Data da última edição da notificação. |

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
u := "https://app.example.com/novidades"
notif, _, err := client.Notifications.Update(ctx, 90, mautic.NotificationInput{URL: &u})
if err != nil {
	return err
}
fmt.Println(notif.URL)
```

