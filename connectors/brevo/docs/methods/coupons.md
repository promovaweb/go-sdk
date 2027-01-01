# Coupons (Brevo SDK para Go)

Gerencia coleções de cupons promocionais e emissão de códigos de desconto.

### Coupons.Create

Adiciona uma lista de códigos de cupom a uma coleção de cupons já existente na conta da Brevo.

**Quando usar:** Abastecer uma coleção promocional com um novo lote de códigos gerados pelo sistema de vendas.

**Rota da API:** `POST /coupons`

```go
func (s *CouponsService) Create(ctx context.Context, req CouponsCreateParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.CollectionID` | `string` | Sim | Identificador único da coleção onde os novos códigos de cupom serão armazenados. |
| `req.Coupons` | `[]string` | Sim | Lista de códigos de cupom a inserir na coleção para distribuição em campanhas. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o cadastro dos cupons e um eventual erro.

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
resp, err := client.Coupons.Create(ctx, brevo.CouponsCreateParams{
	CollectionID: "col_verao",
	Coupons:      []string{"VERAO10", "VERAO20"},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Coupons.CreateCollection

Cria uma nova coleção de cupons com cupom padrão de reserva, data opcional de validade e alertas de estoque baixo ou vencimento.

**Quando usar:** Preparar uma nova campanha de descontos definindo o código de contingência e o prazo de validade.

**Rota da API:** `POST /couponCollections`

```go
func (s *CouponsService) CreateCollection(ctx context.Context, req CouponsCreateCollectionParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.DefaultCoupon` | `string` | Sim | Código de cupom reserva usado automaticamente caso os cupons individuais da coleção acabem. |
| `req.ExpirationDate` | `string` | Não | Data e hora opcionais de vencimento da coleção de cupons no formato RFC3339. |
| `req.Name` | `string` | Sim | Nome único para identificar a coleção de cupons na conta. |
| `req.RemainingCouponsAlert` | `*int64` | Não | Quantidade mínima opcional de cupons restantes para a Brevo enviar um alerta por e-mail sobre estoque baixo. |
| `req.RemainingDaysAlert` | `*int64` | Não | Número opcional de dias antes do vencimento para a Brevo enviar um alerta por e-mail. |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador em texto da coleção criada, a resposta HTTP da Brevo e um eventual erro.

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
res, _, err := client.Coupons.CreateCollection(ctx, brevo.CouponsCreateCollectionParams{
	Name:           "Campanha de Verao",
	DefaultCoupon:  "PROMO5",
	ExpirationDate: "2027-12-31T23:59:59Z",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Coupons.GetCollection

Consulta os detalhes de uma coleção de cupons pelo seu identificador, incluindo validade, alertas e saldo restante.

**Quando usar:** Verificar quantos códigos ainda restam disponíveis em uma coleção antes de disparar uma ação promocional.

**Rota da API:** `GET /couponCollections/{id}`

```go
func (s *CouponsService) GetCollection(ctx context.Context, id string) (CouponCollection, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da coleção de cupons que se deseja consultar. |

**Retorno:** `(CouponCollection, *Response, error)`. Devolve os dados da coleção de cupons encontrada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora em que a coleção de cupons foi criada. |
| `DefaultCoupon` | `string` | Código de cupom padrão usado como reserva quando não restam cupons exclusivos na coleção. |
| `ExpirationDate` | `string` | Data e hora de validade da coleção de cupons no formato RFC3339. |
| `ID` | `string` | Identificador único da coleção de cupons. |
| `Name` | `string` | Nome atribuído à coleção de cupons. |
| `RemainingCoupons` | `int64` | Quantidade de cupons disponíveis na coleção que ainda não foram enviados. |
| `RemainingCouponsAlert` | `int64` | Limite mínimo de cupons restantes que dispara um aviso por e-mail quando atingido. |
| `RemainingDaysAlert` | `int64` | Quantidade de dias antes do vencimento em que um aviso por e-mail será disparado. |
| `TotalCoupons` | `int64` | Quantidade total de cupons cadastrados na coleção. |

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
col, _, err := client.Coupons.GetCollection(ctx, "col_verao")
if err != nil {
	return err
}
fmt.Println(col.Name, col.RemainingCoupons)
```

### Coupons.ListCollections

Lista as coleções de cupons cadastradas na conta da Brevo, com opção de ordenação.

**Quando usar:** Exibir no painel administrativo todas as coleções de cupons ativas para seleção em campanhas.

**Rota da API:** `GET /couponCollections`

```go
func (s *CouponsService) ListCollections(ctx context.Context, opts *CouponsListCollectionsOptions) (CouponCollection, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de coleções retornadas por página. |
| `opts.Offset` | `*int64` | Não | Número de registros a pular no início da listagem para paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação aplicada aos resultados (como crescente ou decrescente). |
| `opts.SortBy` | `string` | Não | Campo usado para ordenar as coleções retornadas (como data de criação, cupons restantes ou data de vencimento). |

**Retorno:** `(CouponCollection, *Response, error)`. Devolve a coleção retornada pela listagem da API, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora em que a coleção de cupons foi criada. |
| `DefaultCoupon` | `string` | Código de cupom padrão usado como reserva quando não restam cupons exclusivos na coleção. |
| `ExpirationDate` | `string` | Data e hora de validade da coleção de cupons no formato RFC3339. |
| `ID` | `string` | Identificador único da coleção de cupons. |
| `Name` | `string` | Nome atribuído à coleção de cupons. |
| `RemainingCoupons` | `int64` | Quantidade de cupons disponíveis na coleção que ainda não foram enviados. |
| `RemainingCouponsAlert` | `int64` | Limite mínimo de cupons restantes que dispara um aviso por e-mail quando atingido. |
| `RemainingDaysAlert` | `int64` | Quantidade de dias antes do vencimento em que um aviso por e-mail será disparado. |
| `TotalCoupons` | `int64` | Quantidade total de cupons cadastrados na coleção. |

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
col, _, err := client.Coupons.ListCollections(ctx, &brevo.CouponsListCollectionsOptions{
	Sort: "desc",
})
if err != nil {
	return err
}
fmt.Println(col.ID, col.Name)
```

### Coupons.UpdateCollection

Atualiza as configurações de uma coleção de cupons existente, como o cupom reserva, a data de validade e os limites de alerta.

**Quando usar:** Prorrogar a validade de uma promoção ou trocar o cupom substituto usado quando o estoque acabar.

**Rota da API:** `PATCH /couponCollections/{id}`

```go
func (s *CouponsService) UpdateCollection(ctx context.Context, id string, req CouponsUpdateCollectionParams) (CouponsUpdateCollectionResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da coleção de cupons que será atualizada. |
| `req.DefaultCoupon` | `string` | Não | Novo código de cupom reserva usado se os cupons da coleção se esgotarem. |
| `req.ExpirationDate` | `string` | Não | Nova data e hora de vencimento da coleção no formato RFC3339. |
| `req.RemainingCouponsAlert` | `*int64` | Não | Nova quantidade mínima de cupons restantes que dispara alerta por e-mail. |
| `req.RemainingDaysAlert` | `*int64` | Não | Novo número de dias antes do vencimento que dispara alerta por e-mail. |

**Retorno:** `(CouponsUpdateCollectionResult, *Response, error)`. Devolve os dados atualizados da coleção de cupons, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `DefaultCoupon` | `string` | Código de cupom padrão salvo na coleção atualizada. |
| `ID` | `string` | Identificador único da coleção de cupons atualizada. |
| `Name` | `string` | Nome da coleção de cupons atualizada. |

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
res, _, err := client.Coupons.UpdateCollection(ctx, "col_verao", brevo.CouponsUpdateCollectionParams{
	DefaultCoupon:  "PROMO10",
	ExpirationDate: "2028-01-31T23:59:59Z",
})
if err != nil {
	return err
}
fmt.Println(res.ID, res.DefaultCoupon)
```

