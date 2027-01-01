# Sun (Eduzz SDK para Go)

Sun é o checkout da Eduzz; este serviço cria carrinhos pré-preenchidos para redirecionar compradores ao pagamento.

### Sun.CreateCart

Cria um carrinho pré-preenchido no checkout Sun e devolve o link de pagamento para redirecionar o comprador. Atenção: cria uma sessão comercial de cobrança e não repete automaticamente.

**Quando usar:** Use para enviar o cliente direto ao checkout já com itens, parcelamento, frete e dados cadastrais preenchidos.

**Rota da API:** `POST /sun/v1/cart`

```go
func (s *SunService) CreateCart(ctx context.Context, in CreateSunCartInput) (SunCart, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.OrderID` | `string` | Sim | Código do pedido no seu sistema para reconciliar o pagamento depois. |
| `in.PostbackURL` | `string` | Sim | Endereço HTTPS para receber notificações de status do carrinho. |
| `in.ReturnURL` | `string` | Sim | Página para onde o comprador volta após finalizar o checkout. |
| `in.Installments` | `int` | Sim | Número padrão de parcelas sugerido no checkout. |
| `in.ShippingValue` | `Decimal` | Sim | Valor do frete em Decimal exato, quando houver entrega física. |
| `in.Items.ProductID` | `string` | Sim | Identificador do produto no MyEduzz. |
| `in.Items.Description` | `string` | Sim | Descrição exibida no resumo do carrinho. |
| `in.Items.Price.Currency` | `string` | Sim | Código ISO 4217 da moeda (por exemplo, BRL ou USD). |
| `in.Items.Price.Value` | `Decimal` | Sim | Valor monetário em Decimal exato, sem arredondamento de ponto flutuante. |
| `in.Items.Quantity` | `int` | Sim | Quantidade do item. |
| `in.Customer.Email` | `string` | Sim | E-mail do comprador. |
| `in.Customer.Name` | `string` | Sim | Nome completo do comprador. |
| `in.Customer.Cellphone` | `string` | Sim | Celular do comprador com DDD. |
| `in.Customer.Document` | `string` | Sim | CPF ou CNPJ do comprador. |
| `in.Customer.Address.Street` | `string` | Sim | Logradouro (rua ou avenida). |
| `in.Customer.Address.Number` | `string` | Sim | Número do imóvel. |
| `in.Customer.Address.Neighborhood` | `string` | Sim | Bairro. |
| `in.Customer.Address.Complement` | `string` | Sim | Complemento do endereço. |
| `in.Customer.Address.PostalCode` | `string` | Sim | CEP ou código postal. |
| `in.Customer.Address.State` | `string` | Sim | Estado ou UF. |

**Retorno:** `(SunCart, *Response, error)`. Devolve o carrinho criado (SunCart) contendo ID, chave e PaymentURL para redirecionar o comprador, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do carrinho criado. |
| `Key` | `string` | Chave pública do carrinho no checkout Sun. |
| `OrderID` | `string` | Código do pedido enviado pelo seu sistema. |
| `PaymentURL` | `string` | Endereço para onde redirecionar o comprador para pagar. |
| `PostbackURL` | `string` | Endereço HTTPS configurado para receber avisos do carrinho. |
| `ReturnURL` | `string` | Página de retorno após a finalização do pagamento. |
| `Installments` | `int` | Número de parcelas pré-selecionado. |
| `Items` | `[]SunCartItem` | Itens incluídos no carrinho. |
| `Customer` | `SunCartCustomer` | Dados do comprador pré-preenchidos no carrinho. |

**Erros para tratar:**

- `ErrBadRequest`: A Eduzz recusou os parâmetros enviados (HTTP 400). Confira campos obrigatórios, datas em UTC e detalhes em APIError.Errors antes de tentar de novo.
- `ErrUnauthorized`: Token ausente, expirado ou invalidado por outro servidor que gerou novo token (HTTP 401). Compartilhe um TokenStore entre instâncias e renove a credencial.
- `ErrForbidden`: O token atual não tem permissão para esta operação (HTTP 403). Revise os escopos OAuth no Console da Eduzz.
- `ErrNotFound`: O recurso informado não foi encontrado na conta (HTTP 404). Confirme o identificador da venda, assinatura, aluno, curso ou evento.
- `ErrUnprocessableEntity`: Os dados enviados violam alguma regra de negócio da Eduzz (HTTP 422). Leia os itens de APIError.Errors para corrigir o pedido.
- `ErrRateLimited`: Limite de chamadas da Eduzz atingido (HTTP 429). Aguarde o intervalo informado em APIError.RetryAfter antes de chamar novamente.
- `ErrServer`: Instabilidade interna na API Eduzz (HTTP 5xx). Leituras repetem conforme a política de retry; escritas exigem conferência antes de reenviar.
- `ErrWriteResponseUnreadable`: A Eduzz aceitou a escrita com status 2xx, mas o corpo da resposta não pôde ser lido. Não repita a operação automaticamente; consulte o estado atual do recurso antes de agir.

**Exemplo:**

```go
cart, _, err := client.Sun.CreateCart(ctx, eduzz.CreateSunCartInput{
	OrderID:      "PED-2026-001",
	ReturnURL:    "https://example.com/obrigado",
	Installments: 6,
	Items: []eduzz.SunCartItem{
		{ProductID: "prod-123", Quantity: 1, Price: eduzz.Money{Value: eduzz.Decimal("197.00"), Currency: "BRL"}, Description: "Curso Completo"},
	},
	Customer: eduzz.SunCartCustomer{
		Name:  "Maria Silva",
		Email: "maria@example.com",
	},
})
if err != nil {
	return err
}
fmt.Println(cart.ID, cart.PaymentURL)
```

