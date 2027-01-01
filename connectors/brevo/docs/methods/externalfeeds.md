# ExternalFeeds (Brevo SDK para Go)

Cadastra e gerencia fontes de dados externas usadas para preencher conteúdo dinâmico em campanhas.

### ExternalFeeds.Create

Cadastra um novo feed externo na Brevo para puxar dados dinâmicos (como produtos ou notícias) de um servidor externo durante o envio de mensagens.

**Quando usar:** Conectar um endpoint próprio para preencher e-mails dinamicamente com vitrines, artigos ou preços atuais.

**Rota da API:** `POST /feeds`

```go
func (s *ExternalFeedsService) Create(ctx context.Context, req CreateFeedParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Name` | `string` | Sim | Nome dado ao feed externo para referência dentro de campanhas e modelos. |
| `req.URL` | `string` | Sim | Endereço público (URL) de onde a Brevo busca os dados externos. |
| `req.AuthType` | `string` | Não | Tipo de autenticação exigido pela fonte externa de dados (por exemplo, básica ou por token). |
| `req.Username` | `string` | Não | Nome de usuário usado na autenticação básica, obrigatório quando o tipo de autenticação for básico. |
| `req.Password` | `Secret` | Não | Senha usada na autenticação básica, obrigatória quando o tipo de autenticação for básico. |
| `req.Token` | `Secret` | Não | Chave de acesso usada na autenticação por token, obrigatória quando o tipo de autenticação for por token. |
| `req.MaxRetries` | `*int64` | Não | Número máximo de novas tentativas caso a requisição à fonte externa falhe. |
| `req.Cache` | `*bool` | Não | Indica se a Brevo deve guardar em cache a resposta da fonte externa para reutilizar nos envios. |
| `req.Headers.Name` | `string` | Sim | Nome de cada cabeçalho HTTP personalizado enviado na requisição ao endereço externo. |
| `req.Headers.Value` | `string` | Sim | Valor de cada cabeçalho HTTP personalizado enviado na requisição ao endereço externo. |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador textual (UUID) do feed externo criado, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único em formato de texto do recurso criado ou referenciado. |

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
res, _, err := client.ExternalFeeds.Create(ctx, brevo.CreateFeedParams{
	Name:     "Ofertas do dia",
	URL:      "https://app.example.com/feeds/ofertas.json",
	AuthType: "none",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### ExternalFeeds.Delete

Remove permanentemente um feed externo cadastrado na conta. Esta exclusão não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** Remover uma fonte de dados externa que foi descontinuada e não deve mais ser consultada nos envios.

**Rota da API:** `DELETE /feeds/{uuid}`

```go
func (s *ExternalFeedsService) Delete(ctx context.Context, uuid string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `uuid` | `string` | Sim | Identificador único (UUID) do feed externo que será excluído permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão do feed e um eventual erro.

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
resp, err := client.ExternalFeeds.Delete(ctx, "feed-uuid-01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### ExternalFeeds.Get

Consulta as configurações completas de um feed externo específico cadastrado na conta.

**Quando usar:** Inspecionar a URL, o cache e os cabeçalhos configurados em um feed externo antes de depurar um modelo dinâmico.

**Rota da API:** `GET /feeds/{uuid}`

```go
func (s *ExternalFeedsService) Get(ctx context.Context, uuid string) (FeedGetResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `uuid` | `string` | Sim | Identificador único (UUID) do feed externo que você deseja consultar. |

**Retorno:** `(FeedGetResult, *Response, error)`. Devolve os detalhes do feed externo (endereço, autenticação, cache e cabeçalhos), a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do feed externo na conta. |
| `Name` | `string` | Nome dado ao feed externo para referenciá-lo em modelos e campanhas. |
| `URL` | `string` | Endereço web da fonte externa de dados consultada pela Brevo. |
| `AuthType` | `string` | Tipo de autenticação usado pela Brevo para acessar a URL do feed externo. |
| `Username` | `*string` | Nome de usuário usado quando o feed utiliza autenticação básica. |
| `Password` | `Secret` | Senha protegida usada quando o feed utiliza autenticação básica. |
| `Token` | `Secret` | Token protegido usado quando o feed utiliza autenticação por token. |
| `Headers` | `[]FeedListResultFeedItemHeaderItem` | Cabeçalhos HTTP personalizados enviados em cada requisição ao feed externo. |
| `MaxRetries` | `int64` | Quantidade máxima de novas tentativas em caso de falha ao consultar o feed. |
| `Cache` | `bool` | Indica se a resposta do feed externo é armazenada em cache pela Brevo. |
| `CreatedAt` | `string` | Data e hora em que o feed externo foi cadastrado. |
| `ModifiedAt` | `string` | Data e hora da última alteração feita nas configurações do feed externo. |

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
feed, _, err := client.ExternalFeeds.Get(ctx, "feed-uuid-01")
if err != nil {
	return err
}
fmt.Println(feed.Name, feed.URL)
```

### ExternalFeeds.List

Lista todos os feeds externos cadastrados na conta, com filtros opcionais por busca de texto e tipo de autenticação.

**Quando usar:** Localizar feeds externos já cadastrados na conta para reutilizá-los em novas campanhas.

**Rota da API:** `GET /feeds`

```go
func (s *ExternalFeedsService) List(ctx context.Context, opts *FeedListOptions) (FeedListResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Search` | `string` | Não | Termo de busca usado para localizar feeds externos pelo nome. |
| `opts.StartDate` | `string` | Não | Data inicial do período usada para filtrar os feeds retornados. |
| `opts.EndDate` | `string` | Não | Data final do período usada para filtrar os feeds retornados. |
| `opts.Sort` | `string` | Não | Ordem de classificação dos feeds retornados. |
| `opts.AuthType` | `string` | Não | Filtra os feeds pelo método de autenticação configurado. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de feeds retornados por página. |
| `opts.Offset` | `*int64` | Não | Posição inicial usada na paginação da lista de feeds. |

**Retorno:** `(FeedListResult, *Response, error)`. Devolve a relação de feeds externos cadastrados, a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de feeds externos cadastrados conforme a consulta. |
| `Feeds` | `[]FeedListResultFeedItem` | Lista com os dados de cada feed externo encontrado. |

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
res, _, err := client.ExternalFeeds.List(ctx, &brevo.FeedListOptions{
	Search: "ofertas",
	Sort:   "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Feeds))
```

### ExternalFeeds.Update

Atualiza o endereço, a autenticação, o cache ou os cabeçalhos de um feed externo já cadastrado.

**Quando usar:** Trocar o endereço, renovar credenciais ou ajustar o cache de um feed externo após mudanças no servidor de origem.

**Rota da API:** `PUT /feeds/{uuid}`

```go
func (s *ExternalFeedsService) Update(ctx context.Context, uuid string, req UpdateFeedParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `uuid` | `string` | Sim | Identificador único (UUID) do feed externo que será atualizado. |
| `req.Name` | `string` | Não | Nome dado ao feed externo para referência dentro de campanhas e modelos. |
| `req.URL` | `string` | Não | Endereço público (URL) de onde a Brevo busca os dados externos. |
| `req.AuthType` | `string` | Não | Tipo de autenticação exigido pela fonte externa de dados (por exemplo, básica ou por token). |
| `req.Username` | `string` | Não | Nome de usuário usado na autenticação básica, obrigatório quando o tipo de autenticação for básico. |
| `req.Password` | `Secret` | Não | Senha usada na autenticação básica, obrigatória quando o tipo de autenticação for básico. |
| `req.Token` | `Secret` | Não | Chave de acesso usada na autenticação por token, obrigatória quando o tipo de autenticação for por token. |
| `req.Headers.Name` | `string` | Sim | Nome de cada cabeçalho HTTP personalizado enviado na requisição ao endereço externo. |
| `req.Headers.Value` | `string` | Sim | Valor de cada cabeçalho HTTP personalizado enviado na requisição ao endereço externo. |
| `req.MaxRetries` | `*int64` | Não | Número máximo de novas tentativas caso a requisição à fonte externa falhe. |
| `req.Cache` | `*bool` | Não | Indica se a Brevo deve guardar em cache a resposta da fonte externa para reutilizar nos envios. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a atualização do feed e um eventual erro.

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
resp, err := client.ExternalFeeds.Update(ctx, "feed-uuid-01", brevo.UpdateFeedParams{
	Name: "Ofertas semanais",
	URL:  "https://app.example.com/feeds/semanais.json",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

