# Tweets (Mautic SDK para Go)

Recursos de tweets cadastrados na integração social do Mautic.

### Tweets.All

Percorre todos os tweets cadastrados no módulo social do Mautic.

**Quando usar:** Liste todas as publicações sociais agendadas ou reutilizáveis sem controlar páginas.

**Rota da API:** Iterador Go que pagina Tweets.List automaticamente.

```go
func (s *TweetsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Tweet, error]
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

**Retorno:** `iter.Seq2[Tweet, error]`. iter.Seq2[Tweet, error] entregando cada tweet.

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
for tw, err := range client.Tweets.All(ctx, mautic.ListOptions{Limit: 50}) {
	if err != nil {
		return err
	}
	fmt.Println(tw.ID, tw.Name)
}
```

### Tweets.BatchCreate

Cadastra vários tweets na biblioteca social em uma só chamada.

**Quando usar:** Suba em lote variações de posts sociais para campanhas.

**Rota da API:** `POST /api/tweets/batch/new`

```go
func (s *TweetsService) BatchCreate(ctx context.Context, items []TweetInput) (BatchResult[Tweet], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do tweet alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do tweet. |
| `items.Description` | `*string` | Não | Observação sobre a publicação. |
| `items.Text` | `*string` | Não | Corpo do tweet. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o recurso social. |
| `items.Category` | `*int` | Não | ID da categoria do tweet. |

**Retorno:** `(BatchResult[Tweet], *Response, error)`. BatchResult[Tweet] com os tweets salvos.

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
n := "Post Lançamento"
txt := "Novidade disponível no portal."
res, _, err := client.Tweets.BatchCreate(ctx, []mautic.TweetInput{{Name: &n, Text: &txt}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Tweets.BatchDelete

Apaga definitivamente os tweets listados em ids.

**Quando usar:** Exclua em lote textos sociais antigos.

**Rota da API:** `DELETE /api/tweets/batch/delete`

```go
func (s *TweetsService) BatchDelete(ctx context.Context, ids []int) (BatchResult[Tweet], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `ids` | `[]int` | Sim | IDs dos tweets a apagar. |

**Retorno:** `(BatchResult[Tweet], *Response, error)`. BatchResult[Tweet] confirmando as remoções.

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
res, _, err := client.Tweets.BatchDelete(ctx, []int{31, 32})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Tweets.BatchReplace

Substitui inteiramente vários tweets via PUT.

**Quando usar:** Reenvie nome, texto e status completos de múltiplos tweets.

**Rota da API:** `PUT /api/tweets/batch/edit`

```go
func (s *TweetsService) BatchReplace(ctx context.Context, items []TweetInput) (BatchResult[Tweet], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do tweet alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do tweet. |
| `items.Description` | `*string` | Não | Observação sobre a publicação. |
| `items.Text` | `*string` | Não | Corpo do tweet. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o recurso social. |
| `items.Category` | `*int` | Não | ID da categoria do tweet. |

**Retorno:** `(BatchResult[Tweet], *Response, error)`. BatchResult[Tweet] após PUT.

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
id := 31
txt := "Texto atualizado do tweet."
res, _, err := client.Tweets.BatchReplace(ctx, []mautic.TweetInput{{ID: &id, Text: &txt}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Tweets.BatchUpdate

Edita parcialmente múltiplos tweets via PATCH.

**Quando usar:** Altere publicação ou redação de vários tweets em lote.

**Rota da API:** `PATCH /api/tweets/batch/edit`

```go
func (s *TweetsService) BatchUpdate(ctx context.Context, items []TweetInput) (BatchResult[Tweet], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `items.ID` | `*int` | Não | ID do tweet alvo em lotes. |
| `items.Name` | `*string` | Não | Nome interno do tweet. |
| `items.Description` | `*string` | Não | Observação sobre a publicação. |
| `items.Text` | `*string` | Não | Corpo do tweet. |
| `items.IsPublished` | `*bool` | Não | Ativa ou desativa o recurso social. |
| `items.Category` | `*int` | Não | ID da categoria do tweet. |

**Retorno:** `(BatchResult[Tweet], *Response, error)`. BatchResult[Tweet] modificado.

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
id := 31
pub := false
res, _, err := client.Tweets.BatchUpdate(ctx, []mautic.TweetInput{{ID: &id, IsPublished: &pub}})
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### Tweets.Create

Cria um novo recurso de tweet na biblioteca social do Mautic.

**Quando usar:** Cadastre um texto social reutilizável em campanhas.

**Rota da API:** `POST /api/tweets/new`

```go
func (s *TweetsService) Create(ctx context.Context, in TweetInput) (Tweet, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `in.ID` | `*int` | Não | ID do tweet alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do tweet. |
| `in.Description` | `*string` | Não | Observação sobre a publicação. |
| `in.Text` | `*string` | Não | Corpo do tweet. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o recurso social. |
| `in.Category` | `*int` | Não | ID da categoria do tweet. |

**Retorno:** `(Tweet, *Response, error)`. Tweet criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do tweet. |
| `Name` | `string` | Nome interno do recurso social. |
| `Description` | `string` | Anotação sobre a campanha do tweet. |
| `Text` | `string` | Texto da publicação social. |
| `IsPublished` | `bool` | Indica se o tweet está publicado para uso. |
| `SentCount` | `FlexInt` | Número de vezes que o tweet foi publicado. |
| `Category` | `*CategorySummary` | Categoria do tweet, se atribuída. |
| `DateAdded` | `Timestamp` | Data de criação do tweet. |
| `DateModified` | `Timestamp` | Data da última edição do tweet. |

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
n := "Convite Live"
txt := "Hoje às 19h teremos transmissão ao vivo."
tw, _, err := client.Tweets.Create(ctx, mautic.TweetInput{Name: &n, Text: &txt})
if err != nil {
	return err
}
fmt.Println(tw.ID)
```

### Tweets.Delete

Remove permanentemente um tweet pelo ID.

**Quando usar:** Apague um recurso social que não será mais usado.

**Rota da API:** `DELETE /api/tweets/{id}/delete`

```go
func (s *TweetsService) Delete(ctx context.Context, id int) (Tweet, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do tweet. |

**Retorno:** `(Tweet, *Response, error)`. Tweet removido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do tweet. |
| `Name` | `string` | Nome interno do recurso social. |
| `Description` | `string` | Anotação sobre a campanha do tweet. |
| `Text` | `string` | Texto da publicação social. |
| `IsPublished` | `bool` | Indica se o tweet está publicado para uso. |
| `SentCount` | `FlexInt` | Número de vezes que o tweet foi publicado. |
| `Category` | `*CategorySummary` | Categoria do tweet, se atribuída. |
| `DateAdded` | `Timestamp` | Data de criação do tweet. |
| `DateModified` | `Timestamp` | Data da última edição do tweet. |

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
tw, _, err := client.Tweets.Delete(ctx, 31)
if err != nil {
	return err
}
fmt.Println(tw.Name)
```

### Tweets.Get

Consulta texto, status de publicação e contagem SentCount de um tweet.

**Quando usar:** Verifique conteúdo e envios de um tweet específico.

**Rota da API:** `GET /api/tweets/{id}`

```go
func (s *TweetsService) Get(ctx context.Context, id int) (Tweet, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do tweet. |

**Retorno:** `(Tweet, *Response, error)`. Tweet encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do tweet. |
| `Name` | `string` | Nome interno do recurso social. |
| `Description` | `string` | Anotação sobre a campanha do tweet. |
| `Text` | `string` | Texto da publicação social. |
| `IsPublished` | `bool` | Indica se o tweet está publicado para uso. |
| `SentCount` | `FlexInt` | Número de vezes que o tweet foi publicado. |
| `Category` | `*CategorySummary` | Categoria do tweet, se atribuída. |
| `DateAdded` | `Timestamp` | Data de criação do tweet. |
| `DateModified` | `Timestamp` | Data da última edição do tweet. |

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
tw, _, err := client.Tweets.Get(ctx, 31)
if err != nil {
	return err
}
fmt.Println(tw.Name, tw.SentCount)
```

### Tweets.List

Lista uma página de tweets cadastrados na instância.

**Quando usar:** Consulte recursos sociais com paginação manual.

**Rota da API:** `GET /api/tweets`

```go
func (s *TweetsService) List(ctx context.Context, opts ListOptions) (Page[Tweet], *Response, error)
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

**Retorno:** `(Page[Tweet], *Response, error)`. Page[Tweet] da consulta.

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
page, _, err := client.Tweets.List(ctx, mautic.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(page.Total)
```

### Tweets.Replace

Sobrescreve integralmente um tweet via PUT.

**Quando usar:** Substitua todo o texto e metadados de um tweet de uma vez.

**Rota da API:** `PUT /api/tweets/{id}/edit`

```go
func (s *TweetsService) Replace(ctx context.Context, id int, in TweetInput) (Tweet, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do tweet. |
| `in.ID` | `*int` | Não | ID do tweet alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do tweet. |
| `in.Description` | `*string` | Não | Observação sobre a publicação. |
| `in.Text` | `*string` | Não | Corpo do tweet. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o recurso social. |
| `in.Category` | `*int` | Não | ID da categoria do tweet. |

**Retorno:** `(Tweet, *Response, error)`. Tweet gravado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do tweet. |
| `Name` | `string` | Nome interno do recurso social. |
| `Description` | `string` | Anotação sobre a campanha do tweet. |
| `Text` | `string` | Texto da publicação social. |
| `IsPublished` | `bool` | Indica se o tweet está publicado para uso. |
| `SentCount` | `FlexInt` | Número de vezes que o tweet foi publicado. |
| `Category` | `*CategorySummary` | Categoria do tweet, se atribuída. |
| `DateAdded` | `Timestamp` | Data de criação do tweet. |
| `DateModified` | `Timestamp` | Data da última edição do tweet. |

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
n := "Convite Atualizado"
txt := "Transmissão confirmada para quinta."
tw, _, err := client.Tweets.Replace(ctx, 31, mautic.TweetInput{Name: &n, Text: &txt})
if err != nil {
	return err
}
fmt.Println(tw.Text)
```

### Tweets.Update

Edita parcialmente texto ou publicação de um tweet via PATCH.

**Quando usar:** Corrija a redação preservando categoria e demais campos.

**Rota da API:** `PATCH /api/tweets/{id}/edit`

```go
func (s *TweetsService) Update(ctx context.Context, id int, in TweetInput) (Tweet, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelamento e prazo máximo da chamada. |
| `id` | `int` | Sim | ID do tweet. |
| `in.ID` | `*int` | Não | ID do tweet alvo em lotes. |
| `in.Name` | `*string` | Não | Nome interno do tweet. |
| `in.Description` | `*string` | Não | Observação sobre a publicação. |
| `in.Text` | `*string` | Não | Corpo do tweet. |
| `in.IsPublished` | `*bool` | Não | Ativa ou desativa o recurso social. |
| `in.Category` | `*int` | Não | ID da categoria do tweet. |

**Retorno:** `(Tweet, *Response, error)`. Tweet atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `FlexInt` | Identificador numérico do tweet. |
| `Name` | `string` | Nome interno do recurso social. |
| `Description` | `string` | Anotação sobre a campanha do tweet. |
| `Text` | `string` | Texto da publicação social. |
| `IsPublished` | `bool` | Indica se o tweet está publicado para uso. |
| `SentCount` | `FlexInt` | Número de vezes que o tweet foi publicado. |
| `Category` | `*CategorySummary` | Categoria do tweet, se atribuída. |
| `DateAdded` | `Timestamp` | Data de criação do tweet. |
| `DateModified` | `Timestamp` | Data da última edição do tweet. |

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
txt := "Começamos em 30 minutos."
tw, _, err := client.Tweets.Update(ctx, 31, mautic.TweetInput{Text: &txt})
if err != nil {
	return err
}
fmt.Println(tw.ID)
```

