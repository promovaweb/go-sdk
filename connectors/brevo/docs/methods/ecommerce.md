# Ecommerce (Brevo SDK para Go)

Sincroniza pedidos, produtos, categorias, carrinhos e configurações de loja virtual com a Brevo.

### Ecommerce.Activate

Ativa o módulo de e-commerce na conta da Brevo para habilitar pedidos, produtos, categorias e atribuição de receita.

**Quando usar:** Habilitar os recursos de loja virtual em uma conta nova antes de sincronizar catálogo e pedidos.

**Rota da API:** `POST /ecommerce/activate`

```go
func (s *EcommerceService) Activate(ctx context.Context) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a ativação do e-commerce e um eventual erro.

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
resp, err := client.Ecommerce.Activate(ctx)
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Ecommerce.AddWishlistItem

Adiciona um produto à lista de desejos de um contato na loja configurada.

**Quando usar:** Registrar o momento em que o cliente salva um produto como favorito na vitrine da loja.

**Rota da API:** `POST /wishlists/{id}/items`

```go
func (s *EcommerceService) AddWishlistItem(ctx context.Context, id string, req EcommerceAddWishlistItemParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da lista de desejos que receberá o produto. |
| `req.AddedAt` | `string` | Não | Data e hora em que o cliente adicionou o produto à lista de desejos. |
| `req.ProductID` | `string` | Sim | Identificador do produto no catálogo que será adicionado à lista de desejos. |
| `req.Quantity` | `*int64` | Não | Quantidade desejada desse produto na lista. |
| `req.VariantID` | `string` | Não | Identificador opcional da variação do produto (como tamanho ou cor). |
| `req.Identifiers.EmailID` | `string` | Não | Endereço de e-mail do contato dono da lista de desejos. |
| `req.Identifiers.ExtID` | `string` | Não | Identificador externo do contato dono da lista de desejos no seu sistema. |
| `req.Identifiers.PhoneID` | `string` | Não | Número de telefone do contato dono da lista de desejos. |
| `req.Name` | `string` | Não | Nome da lista de desejos onde o item está sendo salvo. |
| `req.StoreID` | `string` | Não | Identificador da loja à qual a lista de desejos pertence. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a inclusão do item na lista de desejos e um eventual erro.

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
resp, err := client.Ecommerce.AddWishlistItem(ctx, "wl_01", brevo.EcommerceAddWishlistItemParams{
	ProductID: "prod_10",
	StoreID:   "store_main",
	Identifiers: brevo.WishlistContactIdentifiersParams{
		EmailID: "ana@example.com",
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Ecommerce.CreateOrder

Registra um pedido ou atualiza o status transacional de um pedido com valores financeiros, itens comprados e dados de cobrança. Esta operação movimenta registros de pedidos/receita, pode disparar automações ao cliente e não é repetida automaticamente em caso de falha.

**Quando usar:** Notificar em tempo real uma compra confirmada ou mudança de status no checkout para alimentar automações e receita.

**Rota da API:** `POST /orders/status`

```go
func (s *EcommerceService) CreateOrder(ctx context.Context, req OrderParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Amount` | `Decimal` | Sim | Valor financeiro total do pedido, incluindo itens, frete e impostos. |
| `req.Billing.Address` | `string` | Não | Endereço completo de cobrança informado no pedido. |
| `req.Billing.City` | `string` | Não | Cidade do endereço de cobrança do pedido. |
| `req.Billing.Country` | `string` | Não | Nome do país do endereço de cobrança do pedido. |
| `req.Billing.CountryCode` | `string` | Não | Código do país do endereço de cobrança do pedido. |
| `req.Billing.PaymentMethod` | `string` | Não | Meio de pagamento utilizado pelo cliente na compra. |
| `req.Billing.Phone` | `string` | Não | Telefone de contato associado aos dados de cobrança do pedido. |
| `req.Billing.PostCode` | `string` | Não | CEP ou código postal do endereço de cobrança. |
| `req.Billing.Region` | `string` | Não | Estado ou região do endereço de cobrança. |
| `req.Coupons` | `[]string` | Não | Lista de códigos de cupons de desconto aplicados ao pedido. |
| `req.CreatedAt` | `string` | Sim | Data e hora em que o pedido foi criado na loja. |
| `req.ID` | `string` | Sim | Identificador único do pedido na sua loja ou sistema de vendas. |
| `req.Identifiers.EmailID` | `string` | Não | Endereço de e-mail do comprador para vincular o pedido ao contato na Brevo. |
| `req.Identifiers.ExtID` | `string` | Não | Identificador externo do comprador no seu sistema. |
| `req.Identifiers.LoyaltySubscriptionID` | `string` | Não | Identificador da inscrição do comprador em programa de fidelidade, quando aplicável. |
| `req.Identifiers.PhoneID` | `string` | Não | Número de telefone do comprador para vincular o pedido ao contato na Brevo. |
| `req.MetaInfo` | `map[string]json.RawMessage` | Não | Metadados adicionais do pedido, como canal de venda, tipo de cliente ou observações personalizadas. |
| `req.Products.Price` | `Decimal` | Sim | Preço unitário pago por cada produto do pedido. |
| `req.Products.ProductID` | `string` | Sim | Identificador do produto comprado, correspondente ao catálogo cadastrado. |
| `req.Products.VariantID` | `string` | Não | Identificador opcional da variação comprada do produto (como cor ou tamanho). |
| `req.Products.Quantity` | `*int64` | Não | Quantidade inteira de unidades compradas desse produto. |
| `req.Products.QuantityFloat` | `Decimal` | Não | Quantidade decimal de unidades compradas desse produto (obrigatório quando a quantidade inteira estiver vazia). |
| `req.Status` | `string` | Sim | Estado atual do pedido (como criado, pago, enviado ou cancelado). |
| `req.StoreID` | `string` | Não | Identificador da loja onde o pedido foi realizado. |
| `req.UpdatedAt` | `string` | Sim | Data e hora da última atualização registrada para o pedido. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o registro ou atualização do pedido e um eventual erro.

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
resp, err := client.Ecommerce.CreateOrder(ctx, brevo.OrderParams{
	ID:        "ord_1001",
	CreatedAt: "2027-01-10T10:00:00Z",
	UpdatedAt: "2027-01-10T10:05:00Z",
	Status:    "paid",
	Amount:    brevo.Decimal("199.90"),
	Identifiers: &brevo.OrderParamsIdentifiers{
		EmailID: "ana@example.com",
	},
	Products: []brevo.OrderParamsProductItem{
		{ProductID: "prod_10", Price: brevo.Decimal("199.90")},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Ecommerce.CreateOrdersBatch

Registra ou atualiza vários pedidos com valores financeiros e produtos de uma só vez em lote. Esta operação movimenta registros de pedidos/receita, pode disparar automações quando não marcada como histórica e não é repetida automaticamente em caso de falha.

**Quando usar:** Importar o histórico de vendas da loja ou enviar blocos periódicos de pedidos em uma única chamada.

**Rota da API:** `POST /orders/status/batch`

```go
func (s *EcommerceService) CreateOrdersBatch(ctx context.Context, req EcommerceCreateOrdersBatchParams) (EcommerceCreateOrdersBatchResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Historical` | `*bool` | Não | Quando verdadeiro, trata os pedidos como importação de histórico e evita disparar fluxos de automação. |
| `req.NotifyURL` | `string` | Não | Endereço webhook opcional que receberá o status do processamento do lote de pedidos. |
| `req.Orders.Amount` | `Decimal` | Sim | Valor financeiro total de cada pedido, incluindo itens, frete e impostos. |
| `req.Orders.Billing.Address` | `string` | Não | Endereço completo de cobrança de cada pedido do lote. |
| `req.Orders.Billing.City` | `string` | Não | Cidade de cobrança de cada pedido do lote. |
| `req.Orders.Billing.Country` | `string` | Não | País de cobrança de cada pedido do lote. |
| `req.Orders.Billing.CountryCode` | `string` | Não | Código do país de cobrança de cada pedido do lote. |
| `req.Orders.Billing.PaymentMethod` | `string` | Não | Meio de pagamento utilizado em cada pedido do lote. |
| `req.Orders.Billing.Phone` | `string` | Não | Telefone informado nos dados de cobrança de cada pedido do lote. |
| `req.Orders.Billing.PostCode` | `string` | Não | CEP ou código postal de cobrança de cada pedido do lote. |
| `req.Orders.Billing.Region` | `string` | Não | Estado ou região de cobrança de cada pedido do lote. |
| `req.Orders.Coupons` | `[]string` | Não | Lista de códigos de cupons aplicados a cada pedido do lote. |
| `req.Orders.CreatedAt` | `string` | Sim | Data e hora de criação de cada pedido na loja. |
| `req.Orders.ID` | `string` | Sim | Identificador único de cada pedido na loja. |
| `req.Orders.Identifiers.EmailID` | `string` | Não | Endereço de e-mail do comprador de cada pedido do lote. |
| `req.Orders.Identifiers.ExtID` | `string` | Não | Identificador externo do comprador de cada pedido do lote. |
| `req.Orders.Identifiers.LoyaltySubscriptionID` | `string` | Não | Identificador da inscrição do comprador em programa de fidelidade, quando houver. |
| `req.Orders.Identifiers.PhoneID` | `string` | Não | Número de telefone do comprador de cada pedido do lote. |
| `req.Orders.MetaInfo` | `map[string]json.RawMessage` | Não | Metadados personalizados extras associados a cada pedido do lote. |
| `req.Orders.Products.Price` | `Decimal` | Sim | Preço unitário de cada produto incluído no pedido. |
| `req.Orders.Products.ProductID` | `string` | Sim | Identificador do produto comprado no catálogo. |
| `req.Orders.Products.VariantID` | `string` | Não | Identificador opcional da variação do produto comprado. |
| `req.Orders.Products.Quantity` | `*int64` | Não | Quantidade inteira de unidades compradas desse produto. |
| `req.Orders.Products.QuantityFloat` | `Decimal` | Não | Quantidade decimal de unidades compradas desse produto (usada quando a quantidade inteira não é informada). |
| `req.Orders.Status` | `string` | Sim | Estado transacional de cada pedido do lote. |
| `req.Orders.StoreID` | `string` | Não | Identificador da loja onde cada pedido foi realizado. |
| `req.Orders.UpdatedAt` | `string` | Sim | Data e hora da última atualização de cada pedido. |

**Retorno:** `(EcommerceCreateOrdersBatchResult, *Response, error)`. Devolve o resultado do envio em lote de pedidos, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BatchID` | `Decimal` | Identificador numérico do lote gerado para acompanhar a requisição. |
| `Count` | `int64` | Quantidade de pedidos incluídos no lote recebido. |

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
res, _, err := client.Ecommerce.CreateOrdersBatch(ctx, brevo.EcommerceCreateOrdersBatchParams{
	Orders: []brevo.OrderParams{
		{
			ID:        "ord_1002",
			CreatedAt: "2027-01-10T11:00:00Z",
			UpdatedAt: "2027-01-10T11:05:00Z",
			Status:    "paid",
			Amount:    brevo.Decimal("89.50"),
			Identifiers: &brevo.OrderParamsIdentifiers{
				EmailID: "ana@example.com",
			},
			Products: []brevo.OrderParamsProductItem{
				{ProductID: "prod_20", Price: brevo.Decimal("89.50")},
			},
		},
	},
})
if err != nil {
	return err
}
fmt.Println(res.BatchID, res.Count)
```

### Ecommerce.CreateProductAlert

Inscreve um contato para receber alertas de um evento específico de produto, como aviso de volta ao estoque. O contato passará a receber notificações configuradas para esse evento.

**Quando usar:** Cadastrar o pedido do cliente na página de produto esgotado para avisá-lo quando o item voltar ao estoque.

**Rota da API:** `POST /products/{id}/alerts/{type}`

```go
func (s *EcommerceService) CreateProductAlert(ctx context.Context, id string, kind string, req EcommerceCreateProductAlertParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador do produto no catálogo que será monitorado pelo alerta. |
| `kind` | `string` | Sim | Tipo de evento de alerta desejado para o produto (por exemplo, back_in_stock para volta ao estoque). |
| `req.ContactIdentifiers.Email` | `string` | Não | Endereço de e-mail do contato que receberá o alerta do produto. |
| `req.ContactIdentifiers.ExtID` | `string` | Não | Identificador externo do contato no seu sistema (tem prioridade quando vários identificadores são enviados). |
| `req.ContactIdentifiers.SMS` | `string` | Não | Número de telefone SMS do contato que receberá o alerta do produto. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o cadastro do alerta de produto e um eventual erro.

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
resp, err := client.Ecommerce.CreateProductAlert(ctx, "prod_10", "back_in_stock", brevo.EcommerceCreateProductAlertParams{
	ContactIdentifiers: &brevo.EcommerceCreateProductParamsContactIdentifiers{
		Email: "ana@example.com",
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Ecommerce.DeleteWishlist

Exclui permanentemente uma lista de desejos e todos os seus produtos, de forma assíncrona. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Apagar uma lista de favoritos inteira quando o cliente exclui a coleção ou encerra a conta na loja.

**Rota da API:** `DELETE /wishlists/{id}`

```go
func (s *EcommerceService) DeleteWishlist(ctx context.Context, id string, opts *EcommerceDeleteWishlistOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da lista de desejos que será excluída. |
| `opts.StoreID` | `string` | Não | Identificador opcional da loja à qual a lista de desejos pertence. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o recebimento da exclusão da lista de desejos e um eventual erro.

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
resp, err := client.Ecommerce.DeleteWishlist(ctx, "wl_01", &brevo.EcommerceDeleteWishlistOptions{
	StoreID: "store_main",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Ecommerce.GetAttributionMetrics

Consulta métricas agregadas de atribuição de vendas (como receita e pedidos convertidos) para uma ou mais campanhas ou automações da Brevo.

**Quando usar:** Consolidar o retorno financeiro de várias campanhas e fluxos em um período para relatórios de marketing.

**Rota da API:** `GET /ecommerce/attribution/metrics`

```go
func (s *EcommerceService) GetAttributionMetrics(ctx context.Context, opts *EcommerceGetAttributionMetricsOptions) (EcommerceGetAttributionMetricsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.PeriodFrom` | `string` | Não | Data e hora inicial do período de análise no formato RFC3339. |
| `opts.PeriodTo` | `string` | Não | Data e hora final do período de análise no formato RFC3339. |
| `opts.EmailCampaignID` | `[]string` | Não | Identificadores de campanhas de e-mail cujas métricas de conversão serão consultadas. |
| `opts.SMSCampaignID` | `[]string` | Não | Identificadores de campanhas de SMS cujas métricas de conversão serão consultadas. |
| `opts.AutomationWorkflowEmailID` | `[]string` | Não | Identificadores de fluxos de automação de e-mail cujas métricas de conversão serão consultadas. |
| `opts.AutomationWorkflowSMSID` | `[]string` | Não | Identificadores de fluxos de automação de SMS cujas métricas de conversão serão consultadas. |

**Retorno:** `(EcommerceGetAttributionMetricsResult, *Response, error)`. Devolve as métricas de atribuição consolidadas para os filtros informados, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Results` | `[]ConversionSourceMetrics` | Lista de métricas de conversão detalhadas por origem (campanha ou automação). |
| `Totals` | `EcommerceGetAttributionMetricsResultTotals` | Totais consolidados somando todas as origens retornadas na consulta. |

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
res, _, err := client.Ecommerce.GetAttributionMetrics(ctx, &brevo.EcommerceGetAttributionMetricsOptions{
	PeriodFrom:      "2027-01-01T00:00:00Z",
	PeriodTo:        "2027-01-31T23:59:59Z",
	EmailCampaignID: []string{"12"},
})
if err != nil {
	return err
}
fmt.Println(res.Totals.Revenue, res.Totals.OrdersCount)
```

### Ecommerce.GetCategory

Consulta os detalhes de uma categoria de produtos do catálogo de e-commerce pelo seu identificador.

**Quando usar:** Conferir o nome e o endereço publicados de uma categoria específica durante a auditoria do catálogo.

**Rota da API:** `GET /categories/{id}`

```go
func (s *EcommerceService) GetCategory(ctx context.Context, id string) (Category, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da categoria de produtos no catálogo. |

**Retorno:** `(Category, *Response, error)`. Devolve os dados da categoria encontrada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedAt` | `string` | Data e hora em UTC de criação da categoria (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |
| `ID` | `string` | Identificador único da categoria consultada. |
| `IsDeleted` | `bool` | Indica se a categoria foi removida do banco de dados da loja. |
| `ModifiedAt` | `string` | Data e hora em UTC da última modificação da categoria (formato YYYY-MM-DDTHH:mm:ss.SSSZ). |
| `Name` | `string` | Nome da categoria de produtos. |
| `URL` | `string` | Endereço web da página da categoria na loja. |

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
cat, _, err := client.Ecommerce.GetCategory(ctx, "cat_livros")
if err != nil {
	return err
}
fmt.Println(cat.ID, cat.Name)
```

### Ecommerce.GetDisplayCurrency

Consulta o código de moeda no padrão ISO 4217 configurado para exibição de valores de e-commerce na conta da Brevo.

**Quando usar:** Confirmar qual moeda a conta usa nos painéis de receita antes de formatar ou comparar valores sincronizados.

**Rota da API:** `GET /ecommerce/config/displayCurrency`

```go
func (s *EcommerceService) GetDisplayCurrency(ctx context.Context) (EcommerceGetDisplayCurrencyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |

**Retorno:** `(EcommerceGetDisplayCurrencyResult, *Response, error)`. Devolve o código de moeda configurado na conta, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `string` | Código da moeda de exibição no padrão ISO 4217 (por exemplo, BRL, USD ou EUR). |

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
cur, _, err := client.Ecommerce.GetDisplayCurrency(ctx)
if err != nil {
	return err
}
fmt.Println(cur.Code)
```

### Ecommerce.GetProduct

Consulta os detalhes completos de um produto do catálogo de e-commerce pelo seu identificador.

**Quando usar:** Verificar preço, estoque e metadados sincronizados de um item específico do catálogo.

**Rota da API:** `GET /products/{id}`

```go
func (s *EcommerceService) GetProduct(ctx context.Context, id string) (Product, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único do produto no catálogo de e-commerce. |

**Retorno:** `(Product, *Response, error)`. Devolve os dados do produto encontrado, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Brand` | `string` | Marca do produto. |
| `Categories` | `[]string` | Lista de identificadores das categorias às quais o produto pertence. |
| `CreatedAt` | `string` | Data e hora em UTC em que o produto foi criado (formato ISO 8601). |
| `Description` | `string` | Texto descritivo com as características do produto. |
| `ID` | `string` | Identificador único do produto consultado. |
| `ImageURL` | `string` | Endereço público absoluto da imagem de capa do produto. |
| `IsDeleted` | `bool` | Indica se o produto foi removido do banco da loja mas ainda permanece registrado na Brevo. |
| `MetaInfo` | `map[string]any` | Metadados adicionais do produto, como fornecedor, fabricante ou informações extras de estoque. |
| `ModifiedAt` | `string` | Data e hora em UTC da última alteração feita no produto (formato ISO 8601). |
| `Name` | `string` | Nome comercial do produto exibido no catálogo. |
| `ParentID` | `string` | Identificador do produto principal quando este item é uma variação. |
| `Price` | `Decimal` | Preço padrão de venda do produto. |
| `AlternativePrice` | `Decimal` | Preço alternativo ou promocional cadastrado para o produto. |
| `S3Original` | `string` | Endereço S3 da imagem original armazenada pela Brevo. |
| `S3ThumbAnalytics` | `string` | Endereço S3 da miniatura da imagem em 120x120 usada na área de análises. |
| `S3ThumbEditor` | `string` | Endereço S3 da miniatura da imagem em 600x400 usada no editor. |
| `SKU` | `string` | Código de controle de estoque (SKU) usado pela loja para identificar o produto. |
| `Stock` | `Decimal` | Quantidade atual disponível em estoque sincronizada a partir da loja. |
| `URL` | `string` | Endereço da página do produto na loja online. |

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
prod, _, err := client.Ecommerce.GetProduct(ctx, "prod_10")
if err != nil {
	return err
}
fmt.Println(prod.ID, prod.Name, prod.Price)
```

### Ecommerce.GetSourceMetrics

Consulta as métricas detalhadas de atribuição de receita e conversões de uma única campanha ou automação da Brevo.

**Quando usar:** Avaliar o desempenho de vendas e o ticket médio gerados por uma campanha ou automação isolada.

**Rota da API:** `GET /ecommerce/attribution/metrics/{conversionSource}/{conversionSourceId}`

```go
func (s *EcommerceService) GetSourceMetrics(ctx context.Context, conversionSource string, conversionSourceID string) (EcommerceGetSourceMetricsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `conversionSource` | `string` | Sim | Tipo da origem de conversão analisada (como campanha de e-mail, SMS ou fluxo de automação). |
| `conversionSourceID` | `string` | Sim | Identificador único da campanha ou automação cujas métricas serão consultadas. |

**Retorno:** `(EcommerceGetSourceMetricsResult, *Response, error)`. Devolve os indicadores detalhados de atribuição da origem informada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `AverageBasket` | `Decimal` | Ticket médio dos pedidos atribuídos a esta campanha ou automação. |
| `ConversionSource` | `string` | Tipo da origem de conversão analisada. |
| `ID` | `Decimal` | Identificador numérico da campanha ou fluxo de automação consultado. |
| `OrdersCount` | `Decimal` | Quantidade total de pedidos atribuídos a esta origem. |
| `Revenue` | `Decimal` | Receita total gerada pelos pedidos atribuídos a esta origem. |
| `NewCustomersCount` | `Decimal` | Quantidade de novos clientes conquistados por meio desta origem. |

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
metrics, _, err := client.Ecommerce.GetSourceMetrics(ctx, "email_campaign", "12")
if err != nil {
	return err
}
fmt.Println(metrics.Revenue, metrics.OrdersCount)
```

### Ecommerce.GetSourceProducts

Lista os produtos vendidos com atribuição ligada a uma única campanha ou automação da Brevo.

**Quando usar:** Identificar quais itens do catálogo mais converteram a partir de uma campanha ou fluxo específico.

**Rota da API:** `GET /ecommerce/attribution/products/{conversionSource}/{conversionSourceId}`

```go
func (s *EcommerceService) GetSourceProducts(ctx context.Context, conversionSource string, conversionSourceID string) (EcommerceGetSourceProductsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `conversionSource` | `string` | Sim | Tipo da origem de conversão analisada (como campanha de e-mail, SMS ou fluxo de automação). |
| `conversionSourceID` | `string` | Sim | Identificador único da campanha ou automação cujas vendas de produtos serão listadas. |

**Retorno:** `(EcommerceGetSourceProductsResult, *Response, error)`. Devolve os produtos vendidos atribuídos à origem consultada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Products` | `[]EcommerceGetSourceProductsResultProductItem` | Lista de produtos que registraram vendas atribuídas à origem consultada. |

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
res, _, err := client.Ecommerce.GetSourceProducts(ctx, "email_campaign", "12")
if err != nil {
	return err
}
fmt.Println(len(res.Products))
```

### Ecommerce.ListCategories

Lista todas as categorias de produtos cadastradas no catálogo de e-commerce da conta, com opções de filtro.

**Quando usar:** Comparar as categorias cadastradas na Brevo com a árvore atual da loja virtual.

**Rota da API:** `GET /categories`

```go
func (s *EcommerceService) ListCategories(ctx context.Context, opts *EcommerceListCategoriesOptions) (EcommerceListCategoriesResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de categorias retornadas por página. |
| `opts.Offset` | `*int64` | Não | Número de registros a pular no início da listagem para paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação aplicada à listagem de categorias. |
| `opts.IDs` | `[]string` | Não | Lista de identificadores de categorias específicas para filtrar na consulta. |
| `opts.Name` | `string` | Não | Filtra as categorias pelo nome cadastrado. |
| `opts.ModifiedSince` | `string` | Não | Filtra categorias modificadas a partir da data e hora informadas. |
| `opts.CreatedSince` | `string` | Não | Retorna apenas categorias criadas a partir da data e hora informadas. |
| `opts.IsDeleted` | `string` | Não | Filtra as categorias conforme estejam marcadas como removidas ou ativas. |

**Retorno:** `(EcommerceListCategoriesResult, *Response, error)`. Devolve a lista de categorias encontradas, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Categories` | `[]Category` | Lista de categorias de produtos retornadas pela consulta. |
| `Count` | `int64` | Quantidade total de categorias encontradas. |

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
res, _, err := client.Ecommerce.ListCategories(ctx, &brevo.EcommerceListCategoriesOptions{
	Sort: "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Categories))
```

### Ecommerce.ListOrders

Lista os pedidos registrados na conta de e-commerce da Brevo, com filtro de data e opção de ordenação secundária estável.

**Quando usar:** Reconciliar os pedidos recebidos na plataforma em um intervalo de datas com o ERP ou loja virtual.

**Rota da API:** `GET /orders`

```go
func (s *EcommerceService) ListOrders(ctx context.Context, opts *EcommerceListOrdersOptions) (OrderList, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de pedidos retornados por página. |
| `opts.Offset` | `*int64` | Não | Número de pedidos a pular no início da listagem para paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação principal aplicada aos pedidos. |
| `opts.SecondarySortByModifiedAt` | `*bool` | Não | Quando verdadeiro, desempata pedidos com a mesma data de criação usando a data de atualização para manter a paginação estável. |
| `opts.ModifiedSince` | `string` | Não | Filtra pedidos modificados a partir da data e hora informadas. |
| `opts.CreatedSince` | `string` | Não | Retorna apenas pedidos criados após a data e hora UTC informadas. |

**Retorno:** `(OrderList, *Response, error)`. Devolve a lista de pedidos encontrados, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de pedidos encontrados para a consulta. |
| `Orders` | `[]OrderSummary` | Lista com o resumo de cada pedido retornado. |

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
res, _, err := client.Ecommerce.ListOrders(ctx, &brevo.EcommerceListOrdersOptions{
	Sort:         "desc",
	CreatedSince: "2027-01-01T00:00:00Z",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Orders))
```

### Ecommerce.ListProducts

Lista os produtos do catálogo de e-commerce da conta, com filtros por preço, preço alternativo, categorias, busca textual e ordenação.

**Quando usar:** Consultar o catálogo sincronizado aplicando filtros de categoria, preço ou busca para conferir consistência.

**Rota da API:** `GET /products`

```go
func (s *EcommerceService) ListProducts(ctx context.Context, opts *EcommerceListProductsOptions) (EcommerceListProductsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.Limit` | `*int64` | Não | Quantidade máxima de produtos retornados por página. |
| `opts.Offset` | `*int64` | Não | Número de produtos a pular no início da listagem para paginação. |
| `opts.Sort` | `string` | Não | Direção da ordenação aplicada à listagem de produtos. |
| `opts.IDs` | `[]string` | Não | Lista de identificadores específicos de produtos para buscar. |
| `opts.Search` | `string` | Não | Termo de busca textual para localizar produtos no catálogo. |
| `opts.Name` | `string` | Não | Filtra os produtos pelo nome cadastrado no catálogo. |
| `opts.PriceLte` | `string` | Não | Filtra produtos cujo preço principal seja menor ou igual ao valor informado. |
| `opts.PriceGte` | `string` | Não | Filtra produtos cujo preço principal seja maior ou igual ao valor informado. |
| `opts.PriceLt` | `string` | Não | Filtra produtos cujo preço principal seja estritamente menor que o valor informado. |
| `opts.PriceGt` | `string` | Não | Filtra produtos cujo preço principal seja estritamente maior que o valor informado. |
| `opts.PriceEq` | `string` | Não | Filtra produtos cujo preço principal seja exatamente igual ao valor informado. |
| `opts.PriceNe` | `string` | Não | Filtra produtos cujo preço principal seja diferente do valor informado. |
| `opts.AlternativePriceLte` | `string` | Não | Filtra produtos cujo preço alternativo seja menor ou igual ao valor informado. |
| `opts.AlternativePriceGte` | `string` | Não | Filtra produtos cujo preço alternativo seja maior ou igual ao valor informado. |
| `opts.AlternativePriceLt` | `string` | Não | Filtra produtos cujo preço alternativo seja estritamente menor que o valor informado. |
| `opts.AlternativePriceGt` | `string` | Não | Filtra produtos cujo preço alternativo seja estritamente maior que o valor informado. |
| `opts.AlternativePriceEq` | `string` | Não | Filtra produtos cujo preço alternativo seja exatamente igual ao valor informado. |
| `opts.AlternativePriceNe` | `string` | Não | Filtra produtos cujo preço alternativo seja diferente do valor informado. |
| `opts.Categories` | `[]string` | Não | Filtra produtos que pertençam aos identificadores de categorias informados. |
| `opts.ModifiedSince` | `string` | Não | Filtra produtos modificados a partir da data e hora informadas. |
| `opts.CreatedSince` | `string` | Não | Retorna apenas produtos criados a partir da data e hora informadas. |
| `opts.SortByField` | `string` | Não | Campo usado para ordenar os produtos retornados (o padrão é a data de criação quando omitido). |
| `opts.IsDeleted` | `string` | Não | Filtra os produtos conforme estejam marcados como removidos ou ativos. |

**Retorno:** `(EcommerceListProductsResult, *Response, error)`. Devolve a lista de produtos encontrados no catálogo, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de produtos retornados. |
| `Products` | `[]Product` | Lista de produtos do catálogo retornados na página. |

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
res, _, err := client.Ecommerce.ListProducts(ctx, &brevo.EcommerceListProductsOptions{
	Categories: []string{"cat_livros"},
	Sort:       "desc",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Products))
```

### Ecommerce.ListWishlists

Lista as listas de desejos associadas a um contato em uma loja de e-commerce.

**Quando usar:** Recuperar os favoritos salvos por um cliente para personalizar recomendações ou exibir na área logada.

**Rota da API:** `GET /wishlists`

```go
func (s *EcommerceService) ListWishlists(ctx context.Context, opts *EcommerceListWishlistsOptions) (EcommerceListWishlistsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `opts.EmailID` | `string` | Não | Endereço de e-mail do contato cujas listas de desejos serão consultadas. |
| `opts.PhoneID` | `string` | Não | Número de telefone do contato cujas listas de desejos serão consultadas. |
| `opts.ExtID` | `string` | Não | Identificador externo do contato no seu sistema. |
| `opts.StoreID` | `string` | Não | Identificador opcional da loja para filtrar as listas de desejos do contato. |

**Retorno:** `(EcommerceListWishlistsResult, *Response, error)`. Devolve as listas de desejos encontradas para o contato, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Count` | `int64` | Quantidade total de listas de desejos do contato. |
| `Wishlists` | `[]EcommerceListWishlistsResultWishlistItem` | Lista com os detalhes e itens de cada lista de desejos encontrada. |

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
res, _, err := client.Ecommerce.ListWishlists(ctx, &brevo.EcommerceListWishlistsOptions{
	EmailID: "ana@example.com",
	StoreID: "store_main",
})
if err != nil {
	return err
}
fmt.Println(res.Count, len(res.Wishlists))
```

### Ecommerce.RemoveWishlistItem

Remove definitivamente um produto de uma lista de desejos específica. Esta ação não pode ser desfeita e não é repetida automaticamente em caso de falha.

**Quando usar:** Retirar um produto da lista de desejos assim que o cliente desmarca o favorito ou conclui a compra.

**Rota da API:** `DELETE /wishlists/{id}/items/{productId}`

```go
func (s *EcommerceService) RemoveWishlistItem(ctx context.Context, id string, productID string, opts *EcommerceRemoveWishlistItemOptions) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da lista de desejos da qual o produto será removido. |
| `productID` | `string` | Sim | Identificador do produto no catálogo que será retirado da lista de desejos. |
| `opts.VariantID` | `string` | Não | Identificador opcional da variação específica do produto que será removida. |
| `opts.StoreID` | `string` | Não | Identificador opcional da loja à qual a lista de desejos pertence. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a remoção do item e um eventual erro.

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
resp, err := client.Ecommerce.RemoveWishlistItem(ctx, "wl_01", "prod_10", &brevo.EcommerceRemoveWishlistItemOptions{
	StoreID: "store_main",
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Ecommerce.SetDisplayCurrency

Define o código de moeda no padrão ISO 4217 usado para exibir valores de vendas e produtos na conta da Brevo.

**Quando usar:** Configurar a moeda padrão da operação logo na implantação do e-commerce na conta.

**Rota da API:** `POST /ecommerce/config/displayCurrency`

```go
func (s *EcommerceService) SetDisplayCurrency(ctx context.Context, req EcommerceSetDisplayCurrencyParams) (EcommerceGetDisplayCurrencyResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Code` | `string` | Sim | Código de três letras da moeda no padrão ISO 4217 (por exemplo, BRL, USD ou EUR). |

**Retorno:** `(EcommerceGetDisplayCurrencyResult, *Response, error)`. Devolve a configuração de moeda atualizada, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `string` | Código da moeda de exibição no padrão ISO 4217 (por exemplo, BRL, USD ou EUR). |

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
cur, _, err := client.Ecommerce.SetDisplayCurrency(ctx, brevo.EcommerceSetDisplayCurrencyParams{
	Code: "BRL",
})
if err != nil {
	return err
}
fmt.Println(cur.Code)
```

### Ecommerce.UpsertCategoriesBatch

Cria ou atualiza várias categorias de produtos no catálogo de e-commerce em uma única requisição em lote.

**Quando usar:** Enviar toda a árvore de categorias da loja de uma só vez durante a carga inicial ou rotina noturna.

**Rota da API:** `POST /categories/batch`

```go
func (s *EcommerceService) UpsertCategoriesBatch(ctx context.Context, req EcommerceUpsertCategoriesBatchParams) (EcommerceUpsertCategoriesBatchResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Categories.DeletedAt` | `string` | Não | Data e hora em que cada categoria foi marcada como removida, quando aplicável. |
| `req.Categories.ID` | `string` | Sim | Identificador único de cada categoria na sua loja. |
| `req.Categories.IsDeleted` | `*bool` | Não | Indica se cada categoria do lote está marcada como excluída no catálogo. |
| `req.Categories.Name` | `string` | Não | Nome de exibição de cada categoria de produtos. |
| `req.Categories.URL` | `string` | Não | Endereço público da página de cada categoria na sua loja. |
| `req.UpdateEnabled` | `*bool` | Não | Quando verdadeiro, atualiza as categorias do lote que já existirem no catálogo em vez de falhar por duplicidade. |

**Retorno:** `(EcommerceUpsertCategoriesBatchResult, *Response, error)`. Devolve o resumo de categorias criadas e atualizadas no lote, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedCount` | `int64` | Quantidade de novas categorias criadas durante o processamento do lote. |
| `UpdatedCount` | `int64` | Quantidade de categorias já existentes que foram atualizadas no lote. |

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
res, _, err := client.Ecommerce.UpsertCategoriesBatch(ctx, brevo.EcommerceUpsertCategoriesBatchParams{
	Categories: []brevo.EcommerceUpsertCategoriesParamsCategoryItem{
		{
			ID:   "cat_livros",
			Name: "Livros",
			URL:  "https://shop.example.com/livros",
		},
	},
})
if err != nil {
	return err
}
fmt.Println(res.CreatedCount, res.UpdatedCount)
```

### Ecommerce.UpsertCategory

Cria uma nova categoria de produtos no catálogo de e-commerce ou atualiza uma categoria já existente.

**Quando usar:** Refletir imediatamente na Brevo a criação ou renomeação de uma categoria feita no painel da loja.

**Rota da API:** `POST /categories`

```go
func (s *EcommerceService) UpsertCategory(ctx context.Context, req EcommerceUpsertCategoryParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.DeletedAt` | `string` | Não | Data e hora em que a categoria foi marcada como removida, quando aplicável. |
| `req.ID` | `string` | Sim | Identificador único da categoria na sua loja. |
| `req.IsDeleted` | `*bool` | Não | Indica se a categoria está marcada como excluída no catálogo. |
| `req.Name` | `string` | Não | Nome de exibição da categoria de produtos. |
| `req.UpdateEnabled` | `*bool` | Não | Quando verdadeiro, atualiza a categoria se ela já existir com o mesmo identificador. |
| `req.URL` | `string` | Não | Endereço público da página da categoria na sua loja. |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador em texto da categoria criada ou atualizada, a resposta HTTP da Brevo e um eventual erro.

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
res, _, err := client.Ecommerce.UpsertCategory(ctx, brevo.EcommerceUpsertCategoryParams{
	ID:   "cat_livros",
	Name: "Livros",
	URL:  "https://shop.example.com/livros",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Ecommerce.UpsertProduct

Cria um novo produto no catálogo de e-commerce da Brevo ou atualiza os dados de um produto já cadastrado.

**Quando usar:** Manter preço, título ou disponibilidade atualizados sempre que um item isolado muda no catálogo da loja.

**Rota da API:** `POST /products`

```go
func (s *EcommerceService) UpsertProduct(ctx context.Context, req EcommerceUpsertProductParams) (StringIDResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Brand` | `string` | Não | Marca ou fabricante do produto. |
| `req.Categories` | `[]string` | Não | Lista de identificadores das categorias às quais o produto pertence. |
| `req.DeletedAt` | `string` | Não | Data e hora em que o produto foi marcado como removido, quando aplicável. |
| `req.Description` | `string` | Não | Texto descritivo com detalhes do produto para referência no catálogo e em campanhas. |
| `req.ID` | `string` | Sim | Identificador único do produto na sua loja. |
| `req.ImageURL` | `string` | Não | Endereço público da imagem principal do produto. |
| `req.IsDeleted` | `*bool` | Não | Indica se o produto está marcado como excluído no catálogo. |
| `req.MetaInfo` | `map[string]json.RawMessage` | Não | Metadados personalizados adicionais sobre o produto. |
| `req.Name` | `string` | Sim | Nome comercial do produto exibido no catálogo. |
| `req.ParentID` | `string` | Não | Identificador do produto principal quando este item representa uma variação. |
| `req.Price` | `Decimal` | Não | Preço principal de venda do produto. |
| `req.AlternativePrice` | `Decimal` | Não | Preço alternativo ou promocional do produto exibido além do preço principal. |
| `req.SKU` | `string` | Não | Código SKU usado para controle interno de estoque do produto. |
| `req.Stock` | `Decimal` | Não | Quantidade atual disponível em estoque do produto. |
| `req.UpdateEnabled` | `*bool` | Não | Quando verdadeiro, atualiza o produto caso já exista um cadastro com o mesmo identificador. |
| `req.URL` | `string` | Não | Endereço público da página do produto na sua loja. |

**Retorno:** `(StringIDResult, *Response, error)`. Devolve o identificador em texto do produto criado ou atualizado, a resposta HTTP da Brevo e um eventual erro.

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
res, _, err := client.Ecommerce.UpsertProduct(ctx, brevo.EcommerceUpsertProductParams{
	ID:    "prod_10",
	Name:  "Guia de Automacao",
	Price: brevo.Decimal("199.90"),
	URL:   "https://shop.example.com/produtos/guia",
})
if err != nil {
	return err
}
fmt.Println(res.ID)
```

### Ecommerce.UpsertProductsBatch

Cria ou atualiza vários produtos do catálogo de e-commerce em uma única chamada em lote.

**Quando usar:** Atualizar preços e estoque de dezenas de produtos em lote após uma virada de tabela ou promoção.

**Rota da API:** `POST /products/batch`

```go
func (s *EcommerceService) UpsertProductsBatch(ctx context.Context, req EcommerceUpsertProductsBatchParams) (EcommerceUpsertCategoriesBatchResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Products.Brand` | `string` | Não | Marca ou fabricante de cada produto do lote. |
| `req.Products.Categories` | `[]string` | Não | Lista de identificadores das categorias associadas a cada produto do lote. |
| `req.Products.DeletedAt` | `string` | Não | Data e hora em que cada produto foi marcado como removido, quando aplicável. |
| `req.Products.Description` | `string` | Não | Texto descritivo com detalhes de cada produto do lote. |
| `req.Products.ID` | `string` | Sim | Identificador único de cada produto na sua loja. |
| `req.Products.ImageURL` | `string` | Não | Endereço público da imagem principal de cada produto do lote. |
| `req.Products.IsDeleted` | `*bool` | Não | Indica se cada produto do lote está marcado como excluído no catálogo. |
| `req.Products.MetaInfo` | `map[string]json.RawMessage` | Não | Metadados personalizados adicionais de cada produto do lote. |
| `req.Products.Name` | `string` | Sim | Nome comercial de cada produto do lote. |
| `req.Products.ParentID` | `string` | Não | Identificador do produto principal quando o item do lote representa uma variação. |
| `req.Products.Price` | `Decimal` | Não | Preço principal de venda de cada produto do lote. |
| `req.Products.AlternativePrice` | `Decimal` | Não | Preço alternativo ou promocional de cada produto do lote. |
| `req.Products.SKU` | `string` | Não | Código SKU de controle de estoque de cada produto do lote. |
| `req.Products.Stock` | `Decimal` | Não | Quantidade disponível em estoque de cada produto do lote. |
| `req.Products.URL` | `string` | Não | Endereço público da página de cada produto na sua loja. |
| `req.UpdateEnabled` | `*bool` | Não | Quando verdadeiro, atualiza os produtos do lote que já existirem no catálogo. |

**Retorno:** `(EcommerceUpsertCategoriesBatchResult, *Response, error)`. Devolve o resumo de produtos criados e atualizados no lote, a resposta HTTP da Brevo e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `CreatedCount` | `int64` | Quantidade de novas categorias criadas durante o processamento do lote. |
| `UpdatedCount` | `int64` | Quantidade de categorias já existentes que foram atualizadas no lote. |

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
res, _, err := client.Ecommerce.UpsertProductsBatch(ctx, brevo.EcommerceUpsertProductsBatchParams{
	Products: []brevo.EcommerceUpsertProductsBatchParamsProductItem{
		{
			ID:    "prod_10",
			Name:  "Guia de Automacao",
			Price: brevo.Decimal("199.90"),
		},
	},
})
if err != nil {
	return err
}
fmt.Println(res.CreatedCount, res.UpdatedCount)
```

### Ecommerce.UpsertWishlist

Cria uma nova lista de desejos para um contato ou substitui integralmente o estado da lista existente, removendo produtos ausentes na lista enviada. O processamento ocorre de forma assíncrona.

**Quando usar:** Sincronizar o estado completo da lista de favoritos de um cliente substituindo a seleção anterior.

**Rota da API:** `PUT /wishlists/{id}`

```go
func (s *EcommerceService) UpsertWishlist(ctx context.Context, id string, req WishlistParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador único da lista de desejos que será criada ou substituída. |
| `req.Historical` | `*bool` | Não | Quando verdadeiro, trata o envio como importação de histórico e evita gerar eventos de item adicionado ou removido. |
| `req.Identifiers.EmailID` | `string` | Não | Endereço de e-mail do contato dono da lista de desejos. |
| `req.Identifiers.ExtID` | `string` | Não | Identificador externo do contato dono da lista de desejos no seu sistema. |
| `req.Identifiers.PhoneID` | `string` | Não | Número de telefone do contato dono da lista de desejos. |
| `req.Items.AddedAt` | `string` | Não | Data e hora em que cada produto foi adicionado à lista de desejos. |
| `req.Items.ProductID` | `string` | Sim | Identificador de cada produto incluído na lista de desejos. |
| `req.Items.Quantity` | `*int64` | Não | Quantidade desejada de cada produto na lista. |
| `req.Items.VariantID` | `string` | Não | Identificador opcional da variação de cada produto incluído na lista. |
| `req.Name` | `string` | Sim | Nome da lista de desejos exibido para organização do contato. |
| `req.StoreID` | `string` | Não | Identificador da loja à qual a lista de desejos pertence. |
| `req.UpdatedAt` | `string` | Não | Data e hora da última atualização da lista de desejos. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o recebimento da atualização da lista de desejos e um eventual erro.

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
resp, err := client.Ecommerce.UpsertWishlist(ctx, "wl_01", brevo.WishlistParams{
	Name:    "Favoritos",
	StoreID: "store_main",
	Identifiers: brevo.WishlistContactIdentifiersParams{
		EmailID: "ana@example.com",
	},
	Items: []brevo.WishlistItemParams{
		{ProductID: "prod_10"},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Ecommerce.UpsertWishlistsBatch

Cria ou substitui várias listas de desejos em lote de forma assíncrona, sincronizando os itens salvos pelos contatos.

**Quando usar:** Migrar ou ressincronizar periodicamente as listas de desejos de vários clientes em uma única requisição.

**Rota da API:** `POST /wishlists/batch`

```go
func (s *EcommerceService) UpsertWishlistsBatch(ctx context.Context, req EcommerceUpsertWishlistsBatchParams) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Wishlists.ID` | `string` | Sim | Identificador único de cada lista de desejos enviada no lote. |
| `req.Wishlists.Historical` | `*bool` | Não | Quando verdadeiro, trata cada lista do lote como dado histórico sem disparar eventos de alteração. |
| `req.Wishlists.Identifiers.EmailID` | `string` | Não | Endereço de e-mail do contato dono de cada lista de desejos do lote. |
| `req.Wishlists.Identifiers.ExtID` | `string` | Não | Identificador externo do contato dono de cada lista de desejos do lote. |
| `req.Wishlists.Identifiers.PhoneID` | `string` | Não | Número de telefone do contato dono de cada lista de desejos do lote. |
| `req.Wishlists.Items.AddedAt` | `string` | Não | Data e hora em que cada produto foi adicionado à respectiva lista de desejos. |
| `req.Wishlists.Items.ProductID` | `string` | Sim | Identificador de cada produto presente na lista de desejos. |
| `req.Wishlists.Items.Quantity` | `*int64` | Não | Quantidade desejada de cada produto presente na lista de desejos. |
| `req.Wishlists.Items.VariantID` | `string` | Não | Identificador opcional da variação de cada produto na lista de desejos. |
| `req.Wishlists.Name` | `string` | Sim | Nome de cada lista de desejos do lote. |
| `req.Wishlists.StoreID` | `string` | Não | Identificador da loja associada a cada lista de desejos do lote. |
| `req.Wishlists.UpdatedAt` | `string` | Não | Data e hora da última atualização de cada lista de desejos do lote. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando o recebimento do lote de listas de desejos e um eventual erro.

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
resp, err := client.Ecommerce.UpsertWishlistsBatch(ctx, brevo.EcommerceUpsertWishlistsBatchParams{
	Wishlists: []brevo.EcommerceUpsertWishlistsParamsWishlistItem{
		{
			ID:      "wl_01",
			Name:    "Favoritos",
			StoreID: "store_main",
			Identifiers: brevo.WishlistContactIdentifiersParams{
				EmailID: "ana@example.com",
			},
			Items: []brevo.WishlistItemParams{
				{ProductID: "prod_10"},
			},
		},
	},
})
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

