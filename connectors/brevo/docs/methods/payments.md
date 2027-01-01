# Payments (Brevo SDK para Go)

Cria, consulta e cancela solicitações de pagamento emitidas pela Brevo.

### Payments.Create

Cria uma cobrança (solicitação de pagamento) para um contato na Brevo e gera o link de pagamento correspondente. Esta ação movimenta cobrança financeira, pode enviar notificação ao cliente final conforme o canal configurado e não tem nova tentativa automática.

**Quando usar:** Para gerar um link de pagamento avulso para um contato a partir de um pedido, renovação ou cobrança feita pelo time comercial.

**Rota da API:** `POST /payments/requests`

```go
func (s *PaymentsService) Create(ctx context.Context, req PaymentsCreateParams) (PaymentsCreateResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `req.Cart.Currency` | `string` | Sim | Código da moeda em que a cobrança será feita (por exemplo, EUR ou USD). |
| `req.Cart.SpecificAmount` | `int64` | Sim | Valor exato da cobrança informado em centavos (número inteiro). |
| `req.Configuration.CustomSuccessURL` | `string` | Sim | Endereço completo (URL absoluta) para redirecionar o cliente depois que o pagamento for concluído. |
| `req.ContactID` | `int64` | Sim | Identificador numérico na Brevo do contato que receberá a solicitação de pagamento. |
| `req.Description` | `string` | Não | Descrição opcional exibida para explicar o motivo da cobrança. |
| `req.Notification.Channel` | `string` | Sim | Canal usado pela Brevo para notificar o contato sobre a solicitação de pagamento. |
| `req.Notification.Text` | `string` | Sim | Mensagem personalizada enviada na notificação para dar contexto ao cliente sobre o pagamento. |
| `req.Reference` | `string` | Sim | Código ou título de referência da cobrança, exibido na página de pagamento. |

**Retorno:** `(PaymentsCreateResult, *Response, error)`. Devolve os dados da solicitação de pagamento criada (incluindo identificador e URL de cobrança), a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `int64` | Identificador numérico único da solicitação de pagamento criada. |
| `URL` | `string` | Link da página de pagamento gerada para enviar ao cliente. |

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
out, _, err := client.Payments.Create(ctx, brevo.PaymentsCreateParams{
	ContactID:   42,
	Reference:   "FAT-2026-0042",
	Description: "Assinatura anual do plano profissional",
	Cart: brevo.CartParams{
		Currency:       "EUR",
		SpecificAmount: 4990,
	},
	Configuration: &brevo.ConfigurationParams{
		CustomSuccessURL: "https://app.example.com/pagamento/sucesso",
	},
	Notification: &brevo.NotificationParams{
		Channel: "email",
		Text:    "Segue o link para concluir o pagamento da sua fatura.",
	},
})
if err != nil {
	return err
}
fmt.Println(out)
```

### Payments.Delete

Exclui permanentemente uma solicitação de pagamento na Brevo. Esta ação altera um registro financeiro de cobrança, não pode ser desfeita e não tem nova tentativa automática.

**Quando usar:** Quando uma cobrança foi emitida com valor incorreto ou o cliente desistiu antes de pagar e o link precisa ser cancelado.

**Rota da API:** `DELETE /payments/requests/{id}`

```go
func (s *PaymentsService) Delete(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual da solicitação de pagamento que será excluída permanentemente. |

**Retorno:** `(*Response, error)`. Devolve a resposta HTTP da Brevo confirmando a exclusão da solicitação de pagamento e um eventual erro.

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
resp, err := client.Payments.Delete(ctx, "pay-exemplo-01")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### Payments.Get

Consulta os detalhes e a situação financeira de uma solicitação de pagamento específica na Brevo. Não executa nova tentativa automática em caso de falha.

**Quando usar:** Para conferir se uma solicitação de pagamento já foi quitada, expirou ou segue pendente antes de liberar um serviço.

**Rota da API:** `GET /payments/requests/{id}`

```go
func (s *PaymentsService) Get(ctx context.Context, id string) (PaymentsGetResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto da requisição em Go usado para cancelamento e prazo limite. |
| `id` | `string` | Sim | Identificador textual da solicitação de pagamento que você deseja consultar. |

**Retorno:** `(PaymentsGetResult, *Response, error)`. Devolve os detalhes completos da solicitação de pagamento (valor, status e dados da cobrança), a resposta HTTP e um eventual erro.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Cart` | `Cart` | Moeda e valor definidos para a solicitação de pagamento. |
| `Configuration` | `*Configuration` | Configurações opcionais aplicadas à página de pagamento. |
| `ContactID` | `int64` | Identificador numérico na Brevo do contato cobrado. |
| `Notification` | `Notification` | Configuração de notificação associada à cobrança. |
| `NumberOfRemindersSent` | `int64` | Quantidade de lembretes de pagamento já enviados ao contato. |
| `Reference` | `string` | Referência da cobrança exibida na página de pagamento. |
| `Status` | `string` | Situação atual da solicitação de pagamento (como pendente ou paga). |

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
payment, _, err := client.Payments.Get(ctx, "pay-exemplo-01")
if err != nil {
	return err
}
fmt.Println(payment)
```

