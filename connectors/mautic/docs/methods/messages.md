# Messages (Mautic SDK para Go)

Mensagens de marketing multicanal combinando e-mail, SMS e notificações.

### Messages.All

Percorre todas as mensagens de marketing multicanal cadastradas no Mautic.

**Quando usar:** Liste todas as composições multicanal (e-mail, SMS, push) sem paginar manualmente.

**Rota da API:** Iterador Go que pagina Messages.List automaticamente.

```go
func (s *MessagesService) All(ctx context.Context, opts ListOptions) iter.Seq2[MarketingMessage, error]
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

**Retorno:** `iter.Seq2[MarketingMessage, error]`. iter.Seq2[MarketingMessage, error] entregando cada mensagem.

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
for msg, err := range client.Messages.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(msg.ID, msg.Name)
}
```

### Messages.BatchCreate

Cadastra várias mensagens de marketing multicanal em uma única requisição.

**Quando usar:** Crie em lote mensagens que combinam e-mail e SMS por preferência do contato.

**Rota da API:** `POST /api/messages/batch/new`

```go
func (s *MessagesService) BatchCreate(ctx context.Context, items []MarketingMessageInput) (BatchResult[MarketingMessage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da mensagem alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da mensagem multicanal. |
| `items.Description` | `*string` | Não | Descrição da comunicação. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a mensagem. |
| `items.Channels.ID` | `FlexInt` | Não | Identificador do vínculo de canal. |
| `items.Channels.Channel` | `string` | Não | Nome do canal ("email", "sms", "notification"). |
| `items.Channels.ChannelID` | `FlexInt` | Não | ID da peça de canal vinculada (ex.: ID do e-mail ou SMS). |
| `items.Channels.IsEnabled` | `*bool` | Não | Indica se este canal está habilitado na mensagem. |
| `items.Channels.Properties` | `json.RawMessage` | Não | Configuração JSON específica do canal. |
| `items.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(BatchResult[MarketingMessage], *Response, error)`. BatchResult[MarketingMessage] com os itens criados.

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
n := "Aviso Renovação"
res, _, err := client.Messages.BatchCreate(ctx, []mautic.MarketingMessageInput{{Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Messages.BatchDelete

Exclui definitivamente as mensagens multicanal listadas em ids.

**Quando usar:** Remova em lote comunicações multicanal antigas.

**Rota da API:** `DELETE /api/messages/batch/delete`

```go
func (s *MessagesService) BatchDelete(ctx context.Context, ids []int) (BatchResult[MarketingMessage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs das mensagens a apagar. |

**Retorno:** `(BatchResult[MarketingMessage], *Response, error)`. BatchResult[MarketingMessage] confirmando a exclusão.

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
res, _, err := client.Messages.BatchDelete(ctx, []int{15, 16})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Messages.BatchReplace

Substitui integralmente várias mensagens multicanal via PUT.

**Quando usar:** Reenvie a definição completa e todos os canais vinculados de múltiplas mensagens.

**Rota da API:** `PUT /api/messages/batch/edit`

```go
func (s *MessagesService) BatchReplace(ctx context.Context, items []MarketingMessageInput) (BatchResult[MarketingMessage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da mensagem alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da mensagem multicanal. |
| `items.Description` | `*string` | Não | Descrição da comunicação. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a mensagem. |
| `items.Channels.ID` | `FlexInt` | Não | Identificador do vínculo de canal. |
| `items.Channels.Channel` | `string` | Não | Nome do canal ("email", "sms", "notification"). |
| `items.Channels.ChannelID` | `FlexInt` | Não | ID da peça de canal vinculada (ex.: ID do e-mail ou SMS). |
| `items.Channels.IsEnabled` | `*bool` | Não | Indica se este canal está habilitado na mensagem. |
| `items.Channels.Properties` | `json.RawMessage` | Não | Configuração JSON específica do canal. |
| `items.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(BatchResult[MarketingMessage], *Response, error)`. BatchResult[MarketingMessage] atualizado.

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
id := 15
n := "Aviso Renovação v2"
res, _, err := client.Messages.BatchReplace(ctx, []mautic.MarketingMessageInput{{ID: &id, Name: &n}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Messages.BatchUpdate

Edita parcialmente múltiplas mensagens multicanal via PATCH.

**Quando usar:** Publique ou despublique várias comunicações multicanal de uma vez.

**Rota da API:** `PATCH /api/messages/batch/edit`

```go
func (s *MessagesService) BatchUpdate(ctx context.Context, items []MarketingMessageInput) (BatchResult[MarketingMessage], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID da mensagem alvo em lotes. |
| `items.Name` | `*string` | Não | Nome da mensagem multicanal. |
| `items.Description` | `*string` | Não | Descrição da comunicação. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa a mensagem. |
| `items.Channels.ID` | `FlexInt` | Não | Identificador do vínculo de canal. |
| `items.Channels.Channel` | `string` | Não | Nome do canal ("email", "sms", "notification"). |
| `items.Channels.ChannelID` | `FlexInt` | Não | ID da peça de canal vinculada (ex.: ID do e-mail ou SMS). |
| `items.Channels.IsEnabled` | `*bool` | Não | Indica se este canal está habilitado na mensagem. |
| `items.Channels.Properties` | `json.RawMessage` | Não | Configuração JSON específica do canal. |
| `items.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(BatchResult[MarketingMessage], *Response, error)`. BatchResult[MarketingMessage] modificado.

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
id := 15
pub := false
res, _, err := client.Messages.BatchUpdate(ctx, []mautic.MarketingMessageInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Messages.Create

Cria uma nova mensagem de marketing multicanal vinculando canais como e-mail e SMS.

**Quando usar:** Monte uma entrega unificada que respeita o canal preferido de cada contato.

**Rota da API:** `POST /api/messages/new`

```go
func (s *MessagesService) Create(ctx context.Context, in MarketingMessageInput) (MarketingMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID da mensagem alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da mensagem multicanal. |
| `in.Description` | `*string` | Não | Descrição da comunicação. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a mensagem. |
| `in.Channels.ID` | `FlexInt` | Não | Identificador do vínculo de canal. |
| `in.Channels.Channel` | `string` | Não | Nome do canal ("email", "sms", "notification"). |
| `in.Channels.ChannelID` | `FlexInt` | Não | ID da peça de canal vinculada (ex.: ID do e-mail ou SMS). |
| `in.Channels.IsEnabled` | `*bool` | Não | Indica se este canal está habilitado na mensagem. |
| `in.Channels.Properties` | `json.RawMessage` | Não | Configuração JSON específica do canal. |
| `in.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(MarketingMessage, *Response, error)`. MarketingMessage criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da mensagem multicanal. |
| `Name` | `string` | Nome interno da comunicação. |
| `Description` | `string` | Notas sobre o propósito da mensagem. |
| `IsPublished` | `bool` | Indica se a mensagem multicanal está ativa. |
| `Channels` | `ListMap[MarketingMessageChannel]` | Vínculos de canais configurados na mensagem. |
| `Category` | `*CategorySummary` | Categoria da mensagem, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro da comunicação. |
| `DateModified` | `Timestamp` | Data da última atualização. |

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
n := "Lembrete Evento"
msg, _, err := client.Messages.Create(ctx, mautic.MarketingMessageInput{Name: &n})
if err != nil {
	return err
}
fmt.Println(msg.ID)
```

### Messages.Delete

Remove permanentemente uma mensagem multicanal pelo ID.

**Quando usar:** Apague uma comunicação multicanal sem uso.

**Rota da API:** `DELETE /api/messages/{id}/delete`

```go
func (s *MessagesService) Delete(ctx context.Context, id int) (MarketingMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da mensagem multicanal. |

**Retorno:** `(MarketingMessage, *Response, error)`. MarketingMessage removida.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da mensagem multicanal. |
| `Name` | `string` | Nome interno da comunicação. |
| `Description` | `string` | Notas sobre o propósito da mensagem. |
| `IsPublished` | `bool` | Indica se a mensagem multicanal está ativa. |
| `Channels` | `ListMap[MarketingMessageChannel]` | Vínculos de canais configurados na mensagem. |
| `Category` | `*CategorySummary` | Categoria da mensagem, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro da comunicação. |
| `DateModified` | `Timestamp` | Data da última atualização. |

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
msg, _, err := client.Messages.Delete(ctx, 15)
if err != nil {
	return err
}
fmt.Println(msg.Name)
```

### Messages.Get

Consulta nome, descrição e canais habilitados de uma mensagem de marketing.

**Quando usar:** Inspecione quais canais (e-mail, SMS, notificação) estão ativos na mensagem.

**Rota da API:** `GET /api/messages/{id}`

```go
func (s *MessagesService) Get(ctx context.Context, id int) (MarketingMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da mensagem. |

**Retorno:** `(MarketingMessage, *Response, error)`. MarketingMessage encontrada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da mensagem multicanal. |
| `Name` | `string` | Nome interno da comunicação. |
| `Description` | `string` | Notas sobre o propósito da mensagem. |
| `IsPublished` | `bool` | Indica se a mensagem multicanal está ativa. |
| `Channels` | `ListMap[MarketingMessageChannel]` | Vínculos de canais configurados na mensagem. |
| `Category` | `*CategorySummary` | Categoria da mensagem, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro da comunicação. |
| `DateModified` | `Timestamp` | Data da última atualização. |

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
msg, _, err := client.Messages.Get(ctx, 15)
if err != nil {
	return err
}
fmt.Println(msg.Name, msg.IsPublished)
```

### Messages.List

Lista uma página de mensagens de marketing multicanal.

**Quando usar:** Pagine comunicações multicanal com filtro de pesquisa.

**Rota da API:** `GET /api/messages`

```go
func (s *MessagesService) List(ctx context.Context, opts ListOptions) (Page[MarketingMessage], *Response, error)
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

**Retorno:** `(Page[MarketingMessage], *Response, error)`. Page[MarketingMessage] da consulta.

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
page, _, err := client.Messages.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Messages.Replace

Sobrescreve integralmente uma mensagem multicanal via PUT.

**Quando usar:** Regrave todos os dados e vínculos de canais de uma mensagem.

**Rota da API:** `PUT /api/messages/{id}/edit`

```go
func (s *MessagesService) Replace(ctx context.Context, id int, in MarketingMessageInput) (MarketingMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da mensagem. |
| `in.ID` | `*int` | Não | ID da mensagem alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da mensagem multicanal. |
| `in.Description` | `*string` | Não | Descrição da comunicação. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a mensagem. |
| `in.Channels.ID` | `FlexInt` | Não | Identificador do vínculo de canal. |
| `in.Channels.Channel` | `string` | Não | Nome do canal ("email", "sms", "notification"). |
| `in.Channels.ChannelID` | `FlexInt` | Não | ID da peça de canal vinculada (ex.: ID do e-mail ou SMS). |
| `in.Channels.IsEnabled` | `*bool` | Não | Indica se este canal está habilitado na mensagem. |
| `in.Channels.Properties` | `json.RawMessage` | Não | Configuração JSON específica do canal. |
| `in.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(MarketingMessage, *Response, error)`. MarketingMessage gravada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da mensagem multicanal. |
| `Name` | `string` | Nome interno da comunicação. |
| `Description` | `string` | Notas sobre o propósito da mensagem. |
| `IsPublished` | `bool` | Indica se a mensagem multicanal está ativa. |
| `Channels` | `ListMap[MarketingMessageChannel]` | Vínculos de canais configurados na mensagem. |
| `Category` | `*CategorySummary` | Categoria da mensagem, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro da comunicação. |
| `DateModified` | `Timestamp` | Data da última atualização. |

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
n := "Lembrete Final"
msg, _, err := client.Messages.Replace(ctx, 15, mautic.MarketingMessageInput{Name: &n})
if err != nil {
	return err
}
fmt.Println(msg.Name)
```

### Messages.Update

Atualiza parcialmente uma mensagem multicanal via PATCH.

**Quando usar:** Ajuste nome ou publicação mantendo os canais configurados.

**Rota da API:** `PATCH /api/messages/{id}/edit`

```go
func (s *MessagesService) Update(ctx context.Context, id int, in MarketingMessageInput) (MarketingMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID da mensagem. |
| `in.ID` | `*int` | Não | ID da mensagem alvo em lotes. |
| `in.Name` | `*string` | Não | Nome da mensagem multicanal. |
| `in.Description` | `*string` | Não | Descrição da comunicação. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa a mensagem. |
| `in.Channels.ID` | `FlexInt` | Não | Identificador do vínculo de canal. |
| `in.Channels.Channel` | `string` | Não | Nome do canal ("email", "sms", "notification"). |
| `in.Channels.ChannelID` | `FlexInt` | Não | ID da peça de canal vinculada (ex.: ID do e-mail ou SMS). |
| `in.Channels.IsEnabled` | `*bool` | Não | Indica se este canal está habilitado na mensagem. |
| `in.Channels.Properties` | `json.RawMessage` | Não | Configuração JSON específica do canal. |
| `in.Category` | `*int` | Não | ID da categoria organizacional. |

**Retorno:** `(MarketingMessage, *Response, error)`. MarketingMessage atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico da mensagem multicanal. |
| `Name` | `string` | Nome interno da comunicação. |
| `Description` | `string` | Notas sobre o propósito da mensagem. |
| `IsPublished` | `bool` | Indica se a mensagem multicanal está ativa. |
| `Channels` | `ListMap[MarketingMessageChannel]` | Vínculos de canais configurados na mensagem. |
| `Category` | `*CategorySummary` | Categoria da mensagem, se definida. |
| `DateAdded` | `Timestamp` | Data de cadastro da comunicação. |
| `DateModified` | `Timestamp` | Data da última atualização. |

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
msg, _, err := client.Messages.Update(ctx, 15, mautic.MarketingMessageInput{IsPublished: &pub})
if err != nil {
	return err
}
fmt.Println(msg.IsPublished)
```

