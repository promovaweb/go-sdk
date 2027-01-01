# LeanPayments (Asaas SDK para Go)

Versão enxuta das operações de cobrança (/v3/lean/payments), que devolve menos campos na resposta para economizar banda e acelerar integrações.

### LeanPayments.All

Percorre automaticamente todas as páginas de cobranças no formato resumido.

**Quando usar:** Para percorrer muitas cobranças com payload reduzido quando links de fatura e splits não são necessários.

**Rota da API:** `GET /v3/lean/payments`

```go
func (s *LeanPaymentsService) All(ctx context.Context, opts PaymentListOptions) iter.Seq2[LeanPayment, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Customer` | `string` | Não | Filtra cobranças de um cliente específico. |
| `opts.CustomerGroupName` | `string` | Não | Filtra cobranças de clientes de um grupo específico. |
| `opts.BillingType` | `BillingType` | Não | Filtra pelo meio de pagamento (PIX, BOLETO, CREDIT_CARD, etc.). |
| `opts.Status` | `PaymentStatus` | Não | Filtra pela situação da cobrança (PENDING, OVERDUE, RECEIVED, etc.). |
| `opts.Subscription` | `string` | Não | Filtra cobranças geradas por uma assinatura específica. |
| `opts.Installment` | `string` | Não | Filtra cobranças pertencentes a um parcelamento específico. |
| `opts.ExternalReference` | `string` | Não | Filtra pelo código de referência do seu sistema. |
| `opts.PaymentDate` | `Date` | Não | Filtra cobranças pagas exatamente nesta data. |
| `opts.InvoiceStatus` | `InvoiceStatus` | Não | Filtra pela situação da nota fiscal vinculada à cobrança. |
| `opts.EstimatedCreditDate` | `Date` | Não | Filtra pela data prevista de crédito exata. |
| `opts.PixQrCodeID` | `string` | Não | Filtra cobranças pagas por um QR Code Pix estático específico. |
| `opts.Anticipated` | `*bool` | Não | Quando preenchido, filtra cobranças já antecipadas (true) ou não (false). |
| `opts.Anticipable` | `*bool` | Não | Quando preenchido, filtra cobranças elegíveis para antecipação (true) ou não (false). |
| `opts.DateCreatedFrom` | `Date` | Não | Data inicial de criação da cobrança (inclusive). |
| `opts.DateCreatedTo` | `Date` | Não | Data final de criação da cobrança (inclusive). |
| `opts.PaymentDateFrom` | `Date` | Não | Data inicial de pagamento (inclusive). |
| `opts.PaymentDateTo` | `Date` | Não | Data final de pagamento (inclusive). |
| `opts.EstimatedCreditDateFrom` | `Date` | Não | Data inicial prevista para crédito (inclusive). |
| `opts.EstimatedCreditDateTo` | `Date` | Não | Data final prevista para crédito (inclusive). |
| `opts.DueDateFrom` | `Date` | Não | Data inicial de vencimento (inclusive). |
| `opts.DueDateTo` | `Date` | Não | Data final de vencimento (inclusive). |
| `opts.User` | `string` | Não | Filtra pelo e-mail do usuário da conta que criou a cobrança. |
| `opts.CheckoutSession` | `string` | Não | Filtra cobranças criadas por uma sessão de checkout específica. |

**Retorno:** `iter.Seq2[LeanPayment, error]`. Retorna um iterador Go (iter.Seq2) sobre todas as cobranças resumidas.

**Erros para tratar:**

- `APIError`: Se receber ErrNoProgress ou ErrTooManyPages, ajuste os filtros ou MaxPages e tente novamente.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
for item, err := range client.Payments.Lean.All(ctx, asaas.PaymentListOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### LeanPayments.CaptureAuthorized

Captura uma cobrança pré-autorizada no cartão usando o endpoint enxuto. Atenção: movimenta dinheiro no cartão do cliente e não pode ser desfeita sem estorno. Nunca é repetida automaticamente.

**Quando usar:** Para capturar uma pré-autorização no cartão recebendo resposta JSON reduzida.

**Rota da API:** `POST /v3/lean/payments/{id}/captureAuthorizedPayment`

```go
func (s *LeanPaymentsService) CaptureAuthorized(ctx context.Context, id string) (LeanPayment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança pré-autorizada. |

**Retorno:** `(LeanPayment, *Response, error)`. Retorna a cobrança capturada no formato resumido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("payment"). |
| `ID` | `string` | Código único da cobrança no Asaas. |
| `DateCreated` | `Date` | Data de criação da cobrança (AAAA-MM-DD). |
| `CustomerID` | `string` | Código do cliente dono da cobrança. |
| `SubscriptionID` | `string` | Código da assinatura que gerou a cobrança, quando houver. |
| `InstallmentID` | `string` | Código do parcelamento ao qual a cobrança pertence, quando houver. |
| `PaymentLinkID` | `string` | Código do link de pagamento que originou a cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido creditado após taxas. |
| `OriginalValue` | `*Money` | Valor original antes de juros ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso. |
| `Description` | `string` | Descrição da cobrança. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança. |
| `CreditCard` | `*CreditCardInfo` | Resumo do cartão usado no pagamento, quando aplicável. |
| `CanBePaidAfterDueDate` | `bool` | Indica se aceita pagamento após o vencimento. |
| `PixTransactionID` | `string` | Código da transação Pix vinculada, quando paga via Pix. |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |
| `DueDate` | `Date` | Data de vencimento atual (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original. |
| `PaymentDate` | `Date` | Data de compensação do pagamento no Asaas. |
| `CustomerPaymentDate` | `Date` | Data em que o cliente pagou a cobrança. |
| `InstallmentNumber` | `*int` | Número da parcela dentro de um parcelamento. |
| `ExternalReference` | `string` | Referência do pedido no seu sistema. |
| `Deleted` | `bool` | Indica se a cobrança foi removida. |
| `Anticipated` | `bool` | Indica se a cobrança já foi antecipada. |
| `Anticipable` | `bool` | Indica se a cobrança pode ser antecipada. |
| `CreditDate` | `Date` | Data de liberação do saldo na conta. |
| `ConfirmedDate` | `Date` | Data em que o pagamento foi confirmado. |
| `TransactionReceiptURL` | `string` | Link do comprovante da transação. |
| `DuplicatedPaymentID` | `string` | Código da cobrança original caso esta tenha sido gerada por duplicação. |
| `Discount` | `*PaymentDiscount` | Regra de desconto da cobrança. |
| `Fine` | `*PaymentFine` | Regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Regra de juros por atraso. |
| `PostalService` | `bool` | Indica envio do boleto pelos Correios. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure para autenticação do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código. Se receber ErrBadRequest, verifique se a pré-autorização ainda está válida.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
res, _, err := client.Payments.Lean.CaptureAuthorized(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### LeanPayments.Create

Cria uma nova cobrança devolvendo a resposta enxuta (/v3/lean/payments). Atenção: pode avisar o cliente final se as notificações dele estiverem ligadas. Nunca é repetida automaticamente.

**Quando usar:** Para criar uma cobrança recebendo de volta apenas os campos essenciais na resposta.

**Rota da API:** `POST /v3/lean/payments`

```go
func (s *LeanPaymentsService) Create(ctx context.Context, in PaymentCreate) (LeanPayment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Customer` | `string` | Sim | Código do cliente que será cobrado (obrigatório). |
| `in.BillingType` | `BillingType` | Sim | Meio de pagamento aceito: BOLETO, CREDIT_CARD, PIX ou UNDEFINED (obrigatório). |
| `in.Value` | `Money` | Sim | Valor da cobrança em reais (obrigatório em cobrança avulsa; omitido ao informar TotalValue ou InstallmentValue em parcelamentos). |
| `in.DueDate` | `Date` | Sim | Data de vencimento da cobrança no formato AAAA-MM-DD (obrigatório). |
| `in.Description` | `*string` | Não | Descrição do produto ou serviço exibida ao cliente (até 500 caracteres). |
| `in.DaysAfterDueDateToRegistrationCancellation` | `*int` | Não | Dias após o vencimento para cancelar automaticamente o boleto não pago. |
| `in.ExternalReference` | `*string` | Não | Identificador da venda ou pedido no seu sistema interno. |
| `in.InstallmentCount` | `*int` | Não | Quantidade de parcelas quando a cobrança for parcelada. |
| `in.TotalValue` | `*Money` | Não | Valor total da venda parcelada em reais (o Asaas divide pelas parcelas). |
| `in.InstallmentValue` | `*Money` | Não | Valor individual de cada parcela em reais. |
| `in.Discount.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de desconto, conforme o campo Type. |
| `in.Discount.DueDateLimitDays` | `*int` | Não | Quantos dias antes do vencimento o desconto ainda vale (0 significa até o dia do vencimento). |
| `in.Discount.Type` | `*DiscountType` | Não | Define se o desconto é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Interest.Value` | `*Decimal` | Não | Percentual de juros ao mês aplicado sobre o valor em atraso. |
| `in.Fine.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de multa por atraso. |
| `in.Fine.Type` | `*FineType` | Não | Define se a multa é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.PostalService` | `*bool` | Não | Quando true, envia o boleto físico pelos Correios ao cliente (sujeito a tarifa do Asaas). |
| `in.Split.WalletID` | `string` | Sim | Código da carteira Asaas que vai receber o repasse (obrigatório). |
| `in.Split.FixedValue` | `*Money` | Não | Valor fixo em reais a repassar por cobrança (use este ou PercentualValue). |
| `in.Split.PercentualValue` | `*Decimal` | Não | Percentual líquido a repassar para a carteira (use este ou FixedValue). |
| `in.Split.TotalFixedValue` | `*Money` | Não | Valor fixo total a dividir entre todas as parcelas de um parcelamento. |
| `in.Split.ExternalReference` | `*string` | Não | Identificador deste repasse no seu sistema. |
| `in.Split.Description` | `*string` | Não | Descrição livre do motivo deste repasse. |
| `in.Callback.SuccessURL` | `string` | Sim | Endereço (URL) do seu site para onde o cliente é levado após pagar. |
| `in.Callback.AutoRedirect` | `*bool` | Não | Quando true, redireciona o cliente automaticamente sem precisar clicar no botão da fatura. |
| `in.PixAutomaticAuthorizationID` | `*string` | Não | Código de autorização do Pix Automático para debitar automaticamente. |

**Retorno:** `(LeanPayment, *Response, error)`. Retorna a cobrança criada no formato resumido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("payment"). |
| `ID` | `string` | Código único da cobrança no Asaas. |
| `DateCreated` | `Date` | Data de criação da cobrança (AAAA-MM-DD). |
| `CustomerID` | `string` | Código do cliente dono da cobrança. |
| `SubscriptionID` | `string` | Código da assinatura que gerou a cobrança, quando houver. |
| `InstallmentID` | `string` | Código do parcelamento ao qual a cobrança pertence, quando houver. |
| `PaymentLinkID` | `string` | Código do link de pagamento que originou a cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido creditado após taxas. |
| `OriginalValue` | `*Money` | Valor original antes de juros ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso. |
| `Description` | `string` | Descrição da cobrança. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança. |
| `CreditCard` | `*CreditCardInfo` | Resumo do cartão usado no pagamento, quando aplicável. |
| `CanBePaidAfterDueDate` | `bool` | Indica se aceita pagamento após o vencimento. |
| `PixTransactionID` | `string` | Código da transação Pix vinculada, quando paga via Pix. |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |
| `DueDate` | `Date` | Data de vencimento atual (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original. |
| `PaymentDate` | `Date` | Data de compensação do pagamento no Asaas. |
| `CustomerPaymentDate` | `Date` | Data em que o cliente pagou a cobrança. |
| `InstallmentNumber` | `*int` | Número da parcela dentro de um parcelamento. |
| `ExternalReference` | `string` | Referência do pedido no seu sistema. |
| `Deleted` | `bool` | Indica se a cobrança foi removida. |
| `Anticipated` | `bool` | Indica se a cobrança já foi antecipada. |
| `Anticipable` | `bool` | Indica se a cobrança pode ser antecipada. |
| `CreditDate` | `Date` | Data de liberação do saldo na conta. |
| `ConfirmedDate` | `Date` | Data em que o pagamento foi confirmado. |
| `TransactionReceiptURL` | `string` | Link do comprovante da transação. |
| `DuplicatedPaymentID` | `string` | Código da cobrança original caso esta tenha sido gerada por duplicação. |
| `Discount` | `*PaymentDiscount` | Regra de desconto da cobrança. |
| `Fine` | `*PaymentFine` | Regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Regra de juros por atraso. |
| `PostalService` | `bool` | Indica envio do boleto pelos Correios. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure para autenticação do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, corrija os campos indicados na mensagem. Em erro de rede ou 5xx, consulte as cobranças do cliente antes de repetir.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
valor, _ := asaas.ParseMoney("150.00", asaas.BRL)
venc, _ := asaas.ParseDate("2027-02-10")
cob, _, err := client.Payments.Lean.Create(ctx, asaas.PaymentCreate{
	Customer:    "cus_000005401844",
	BillingType: asaas.BillingTypePix,
	Value:       valor,
	DueDate:     venc,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.Status)
```

### LeanPayments.CreateWithCreditCard

Cria e processa uma cobrança no cartão de crédito devolvendo a resposta enxuta. Atenção: movimenta dinheiro no cartão do cliente, pode avisar o cliente final e não pode ser desfeita automaticamente. Nunca é repetida automaticamente.

**Quando usar:** Para processar uma cobrança no cartão recebendo resposta JSON reduzida.

**Rota da API:** `POST /v3/lean/payments/`

```go
func (s *LeanPaymentsService) CreateWithCreditCard(ctx context.Context, in PaymentCreateWithCreditCard) (LeanPayment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Customer` | `string` | Sim | Código do cliente cobrado (obrigatório). |
| `in.BillingType` | `BillingType` | Sim | Meio de pagamento (CREDIT_CARD, obrigatório). |
| `in.Value` | `Money` | Sim | Valor da cobrança em reais. |
| `in.DueDate` | `Date` | Sim | Data de vencimento da cobrança (obrigatório). |
| `in.Description` | `*string` | Não | Descrição exibida na fatura. |
| `in.DaysAfterDueDateToRegistrationCancellation` | `*int` | Não | Dias após o vencimento para cancelamento automático, quando aplicável. |
| `in.ExternalReference` | `*string` | Não | Código do pedido no seu sistema. |
| `in.InstallmentCount` | `*int` | Não | Número de parcelas no cartão. |
| `in.TotalValue` | `*Money` | Não | Valor total da compra parcelada em reais. |
| `in.InstallmentValue` | `*Money` | Não | Valor de cada parcela em reais. |
| `in.Discount.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de desconto, conforme o campo Type. |
| `in.Discount.DueDateLimitDays` | `*int` | Não | Quantos dias antes do vencimento o desconto ainda vale (0 significa até o dia do vencimento). |
| `in.Discount.Type` | `*DiscountType` | Não | Define se o desconto é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Interest.Value` | `*Decimal` | Não | Percentual de juros ao mês aplicado sobre o valor em atraso. |
| `in.Fine.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de multa por atraso. |
| `in.Fine.Type` | `*FineType` | Não | Define se a multa é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.PostalService` | `*bool` | Não | Indica envio pelos Correios (não usado em cartão). |
| `in.Split.WalletID` | `string` | Sim | Código da carteira Asaas que vai receber o repasse (obrigatório). |
| `in.Split.FixedValue` | `*Money` | Não | Valor fixo em reais a repassar por cobrança (use este ou PercentualValue). |
| `in.Split.PercentualValue` | `*Decimal` | Não | Percentual líquido a repassar para a carteira (use este ou FixedValue). |
| `in.Split.TotalFixedValue` | `*Money` | Não | Valor fixo total a dividir entre todas as parcelas de um parcelamento. |
| `in.Split.ExternalReference` | `*string` | Não | Identificador deste repasse no seu sistema. |
| `in.Split.Description` | `*string` | Não | Descrição livre do motivo deste repasse. |
| `in.Callback.SuccessURL` | `string` | Sim | Endereço (URL) do seu site para onde o cliente é levado após pagar. |
| `in.Callback.AutoRedirect` | `*bool` | Não | Quando true, redireciona o cliente automaticamente sem precisar clicar no botão da fatura. |
| `in.PixAutomaticAuthorizationID` | `*string` | Não | Código de autorização do Pix Automático, quando aplicável. |
| `in.CreditCard.HolderName` | `string` | Sim | Nome do titular exatamente como impresso no cartão. |
| `in.CreditCard.Number` | `string` | Sim | Número completo do cartão (PAN) ou número oficial da nota fiscal. |
| `in.CreditCard.ExpiryMonth` | `string` | Sim | Mês de validade do cartão com dois dígitos ("01" a "12"). |
| `in.CreditCard.ExpiryYear` | `string` | Sim | Ano de validade do cartão com quatro dígitos (por exemplo, "2029"). |
| `in.CreditCard.CCV` | `string` | Sim | Código de segurança do cartão (3 ou 4 dígitos no verso). |
| `in.CreditCardHolderInfo.Name` | `string` | Sim | Nome identificador do item, produto, link, webhook ou titular. |
| `in.CreditCardHolderInfo.Email` | `string` | Sim | Endereço de e-mail principal. |
| `in.CreditCardHolderInfo.CPFCNPJ` | `string` | Sim | CPF ou CNPJ, só com números. |
| `in.CreditCardHolderInfo.PostalCode` | `string` | Sim | CEP do endereço, só com números. |
| `in.CreditCardHolderInfo.AddressNumber` | `string` | Sim | Número do imóvel no endereço. |
| `in.CreditCardHolderInfo.AddressComplement` | `*string` | Não | Complemento opcional do endereço (apartamento, sala ou bloco). |
| `in.CreditCardHolderInfo.Phone` | `string` | Sim | Telefone fixo com DDD, só com números. |
| `in.CreditCardHolderInfo.MobilePhone` | `*string` | Não | Telefone celular com DDD, só com números. |
| `in.CreditCardToken` | `*string` | Não | Token de cartão já salvo anteriormente para cobrar sem pedir o número de novo. |
| `in.AuthorizeOnly` | `*bool` | Não | Quando true, apenas reserva o limite no cartão (pré-autorização) sem capturar ainda. |
| `in.RemoteIP` | `string` | Sim | Endereço IP do comprador no momento da transação, exigido pela análise antifraude. |
| `in.ThreeDSecure.CallbackURL` | `string` | Sim | URL para onde o comprador volta após concluir o desafio 3D Secure (3DS2). |
| `in.DeviceInfo.ColorDepth` | `int` | Sim | Profundidade de cor da tela do comprador em bits (por exemplo, 24). |
| `in.DeviceInfo.ScreenHeight` | `int` | Sim | Altura da tela do navegador do comprador em pixels. |
| `in.DeviceInfo.ScreenWidth` | `int` | Sim | Largura da tela do navegador do comprador em pixels. |
| `in.DeviceInfo.TimeZoneOffset` | `int` | Sim | Diferença de fuso horário do navegador do comprador em horas. |
| `in.DeviceInfo.Language` | `string` | Sim | Idioma do navegador do comprador (por exemplo, "pt-BR"). |
| `in.DeviceInfo.UserAgent` | `string` | Sim | Texto User-Agent do navegador do comprador para análise 3D Secure. |
| `in.DeviceInfo.RemoteIP` | `string` | Sim | Endereço IP do comprador no momento da transação, exigido pelo antifraude. |

**Retorno:** `(LeanPayment, *Response, error)`. Retorna a cobrança processada no formato resumido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("payment"). |
| `ID` | `string` | Código único da cobrança no Asaas. |
| `DateCreated` | `Date` | Data de criação da cobrança (AAAA-MM-DD). |
| `CustomerID` | `string` | Código do cliente dono da cobrança. |
| `SubscriptionID` | `string` | Código da assinatura que gerou a cobrança, quando houver. |
| `InstallmentID` | `string` | Código do parcelamento ao qual a cobrança pertence, quando houver. |
| `PaymentLinkID` | `string` | Código do link de pagamento que originou a cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido creditado após taxas. |
| `OriginalValue` | `*Money` | Valor original antes de juros ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso. |
| `Description` | `string` | Descrição da cobrança. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança. |
| `CreditCard` | `*CreditCardInfo` | Resumo do cartão usado no pagamento, quando aplicável. |
| `CanBePaidAfterDueDate` | `bool` | Indica se aceita pagamento após o vencimento. |
| `PixTransactionID` | `string` | Código da transação Pix vinculada, quando paga via Pix. |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |
| `DueDate` | `Date` | Data de vencimento atual (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original. |
| `PaymentDate` | `Date` | Data de compensação do pagamento no Asaas. |
| `CustomerPaymentDate` | `Date` | Data em que o cliente pagou a cobrança. |
| `InstallmentNumber` | `*int` | Número da parcela dentro de um parcelamento. |
| `ExternalReference` | `string` | Referência do pedido no seu sistema. |
| `Deleted` | `bool` | Indica se a cobrança foi removida. |
| `Anticipated` | `bool` | Indica se a cobrança já foi antecipada. |
| `Anticipable` | `bool` | Indica se a cobrança pode ser antecipada. |
| `CreditDate` | `Date` | Data de liberação do saldo na conta. |
| `ConfirmedDate` | `Date` | Data em que o pagamento foi confirmado. |
| `TransactionReceiptURL` | `string` | Link do comprovante da transação. |
| `DuplicatedPaymentID` | `string` | Código da cobrança original caso esta tenha sido gerada por duplicação. |
| `Discount` | `*PaymentDiscount` | Regra de desconto da cobrança. |
| `Fine` | `*PaymentFine` | Regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Regra de juros por atraso. |
| `PostalService` | `bool` | Indica envio do boleto pelos Correios. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure para autenticação do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, verifique os dados do cartão ou a recusa da operadora. Em erro de rede ou 5xx, consulte as cobranças do cliente antes de tentar novamente.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
valor, _ := asaas.ParseMoney("150.00", asaas.BRL)
venc, _ := asaas.ParseDate("2027-02-10")
token := "tok_card_exemplo"
cob, _, err := client.Payments.Lean.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{
	Customer:        "cus_000005401844",
	BillingType:     asaas.BillingTypeCreditCard,
	Value:           valor,
	DueDate:         venc,
	CreditCardToken: &token,
	RemoteIP:        "198.51.100.10",
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.Status)
```

### LeanPayments.Delete

Remove uma cobrança usando o endpoint enxuto (exclusão lógica). Nunca é repetida automaticamente.

**Quando usar:** Para remover uma cobrança usando a rota enxuta.

**Rota da API:** `DELETE /v3/lean/payments/{id}`

```go
func (s *LeanPaymentsService) Delete(ctx context.Context, id string) (PaymentDeleteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança a remover. |

**Retorno:** `(PaymentDeleteResult, *Response, error)`. Retorna o código da cobrança removida e Deleted igual a true pela rota enxuta.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código da cobrança removida. |
| `Deleted` | `bool` | Confirma que a cobrança foi removida (true). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da cobrança ou se ela já foi removida.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
res, _, err := client.Payments.Lean.Delete(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### LeanPayments.Get

Busca a versão resumida de uma cobrança pelo código dela (/v3/lean/payments/{id}). Use quando não precisar de links de fatura, splits nem chargeback.

**Quando usar:** Para consultar uma cobrança recebendo só os campos essenciais, reduzindo o tamanho da resposta JSON.

**Rota da API:** `GET /v3/lean/payments/{id}`

```go
func (s *LeanPaymentsService) Get(ctx context.Context, id string) (LeanPayment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único da cobrança no Asaas. |

**Retorno:** `(LeanPayment, *Response, error)`. Retorna o resumo da cobrança (LeanPayment) com menos campos que o endpoint completo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("payment"). |
| `ID` | `string` | Código único da cobrança no Asaas. |
| `DateCreated` | `Date` | Data de criação da cobrança (AAAA-MM-DD). |
| `CustomerID` | `string` | Código do cliente dono da cobrança. |
| `SubscriptionID` | `string` | Código da assinatura que gerou a cobrança, quando houver. |
| `InstallmentID` | `string` | Código do parcelamento ao qual a cobrança pertence, quando houver. |
| `PaymentLinkID` | `string` | Código do link de pagamento que originou a cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido creditado após taxas. |
| `OriginalValue` | `*Money` | Valor original antes de juros ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso. |
| `Description` | `string` | Descrição da cobrança. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança. |
| `CreditCard` | `*CreditCardInfo` | Resumo do cartão usado no pagamento, quando aplicável. |
| `CanBePaidAfterDueDate` | `bool` | Indica se aceita pagamento após o vencimento. |
| `PixTransactionID` | `string` | Código da transação Pix vinculada, quando paga via Pix. |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |
| `DueDate` | `Date` | Data de vencimento atual (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original. |
| `PaymentDate` | `Date` | Data de compensação do pagamento no Asaas. |
| `CustomerPaymentDate` | `Date` | Data em que o cliente pagou a cobrança. |
| `InstallmentNumber` | `*int` | Número da parcela dentro de um parcelamento. |
| `ExternalReference` | `string` | Referência do pedido no seu sistema. |
| `Deleted` | `bool` | Indica se a cobrança foi removida. |
| `Anticipated` | `bool` | Indica se a cobrança já foi antecipada. |
| `Anticipable` | `bool` | Indica se a cobrança pode ser antecipada. |
| `CreditDate` | `Date` | Data de liberação do saldo na conta. |
| `ConfirmedDate` | `Date` | Data em que o pagamento foi confirmado. |
| `TransactionReceiptURL` | `string` | Link do comprovante da transação. |
| `DuplicatedPaymentID` | `string` | Código da cobrança original caso esta tenha sido gerada por duplicação. |
| `Discount` | `*PaymentDiscount` | Regra de desconto da cobrança. |
| `Fine` | `*PaymentFine` | Regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Regra de juros por atraso. |
| `PostalService` | `bool` | Indica envio do boleto pelos Correios. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure para autenticação do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da cobrança na conta selecionada.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
res, _, err := client.Payments.Lean.Get(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### LeanPayments.List

Lista cobranças em formato resumido e paginado (/v3/lean/payments). Ideal para listagens grandes com menor tráfego de rede.

**Quando usar:** Para listar grandes volumes de cobranças com respostas menores e menos uso de banda.

**Rota da API:** `GET /v3/lean/payments`

```go
func (s *LeanPaymentsService) List(ctx context.Context, opts PaymentListOptions) (Page[LeanPayment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Customer` | `string` | Não | Filtra cobranças de um cliente específico. |
| `opts.CustomerGroupName` | `string` | Não | Filtra cobranças de clientes de um grupo específico. |
| `opts.BillingType` | `BillingType` | Não | Filtra pelo meio de pagamento (PIX, BOLETO, CREDIT_CARD, etc.). |
| `opts.Status` | `PaymentStatus` | Não | Filtra pela situação da cobrança (PENDING, OVERDUE, RECEIVED, etc.). |
| `opts.Subscription` | `string` | Não | Filtra cobranças geradas por uma assinatura específica. |
| `opts.Installment` | `string` | Não | Filtra cobranças pertencentes a um parcelamento específico. |
| `opts.ExternalReference` | `string` | Não | Filtra pelo código de referência do seu sistema. |
| `opts.PaymentDate` | `Date` | Não | Filtra cobranças pagas exatamente nesta data. |
| `opts.InvoiceStatus` | `InvoiceStatus` | Não | Filtra pela situação da nota fiscal vinculada à cobrança. |
| `opts.EstimatedCreditDate` | `Date` | Não | Filtra pela data prevista de crédito exata. |
| `opts.PixQrCodeID` | `string` | Não | Filtra cobranças pagas por um QR Code Pix estático específico. |
| `opts.Anticipated` | `*bool` | Não | Quando preenchido, filtra cobranças já antecipadas (true) ou não (false). |
| `opts.Anticipable` | `*bool` | Não | Quando preenchido, filtra cobranças elegíveis para antecipação (true) ou não (false). |
| `opts.DateCreatedFrom` | `Date` | Não | Data inicial de criação da cobrança (inclusive). |
| `opts.DateCreatedTo` | `Date` | Não | Data final de criação da cobrança (inclusive). |
| `opts.PaymentDateFrom` | `Date` | Não | Data inicial de pagamento (inclusive). |
| `opts.PaymentDateTo` | `Date` | Não | Data final de pagamento (inclusive). |
| `opts.EstimatedCreditDateFrom` | `Date` | Não | Data inicial prevista para crédito (inclusive). |
| `opts.EstimatedCreditDateTo` | `Date` | Não | Data final prevista para crédito (inclusive). |
| `opts.DueDateFrom` | `Date` | Não | Data inicial de vencimento (inclusive). |
| `opts.DueDateTo` | `Date` | Não | Data final de vencimento (inclusive). |
| `opts.User` | `string` | Não | Filtra pelo e-mail do usuário da conta que criou a cobrança. |
| `opts.CheckoutSession` | `string` | Não | Filtra cobranças criadas por uma sessão de checkout específica. |

**Retorno:** `(Page[LeanPayment], *Response, error)`. Retorna uma página de cobranças resumidas (LeanPayment).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise o formato das datas (AAAA-MM-DD) e os filtros.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
page, _, err := client.Payments.Lean.List(ctx, asaas.PaymentListOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### LeanPayments.ReceiveInCash

Marca uma cobrança como recebida em dinheiro usando o endpoint enxuto. Se NotifyCustomer for true, avisa o cliente final. Nunca é repetida automaticamente.

**Quando usar:** Para dar baixa manual em dinheiro recebendo resposta JSON reduzida.

**Rota da API:** `POST /v3/lean/payments/{id}/receiveInCash`

```go
func (s *LeanPaymentsService) ReceiveInCash(ctx context.Context, id string, in PaymentReceiveInCash) (LeanPayment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança. |
| `in.PaymentDate` | `*Date` | Não | Data em que o cliente efetuou o pagamento (AAAA-MM-DD). |
| `in.Value` | `*Money` | Não | Valor recebido em reais. |
| `in.NotifyCustomer` | `*bool` | Não | Quando true, envia aviso ao cliente confirmando que a cobrança foi quitada. |

**Retorno:** `(LeanPayment, *Response, error)`. Retorna a cobrança atualizada no formato resumido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("payment"). |
| `ID` | `string` | Código único da cobrança no Asaas. |
| `DateCreated` | `Date` | Data de criação da cobrança (AAAA-MM-DD). |
| `CustomerID` | `string` | Código do cliente dono da cobrança. |
| `SubscriptionID` | `string` | Código da assinatura que gerou a cobrança, quando houver. |
| `InstallmentID` | `string` | Código do parcelamento ao qual a cobrança pertence, quando houver. |
| `PaymentLinkID` | `string` | Código do link de pagamento que originou a cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido creditado após taxas. |
| `OriginalValue` | `*Money` | Valor original antes de juros ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso. |
| `Description` | `string` | Descrição da cobrança. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança. |
| `CreditCard` | `*CreditCardInfo` | Resumo do cartão usado no pagamento, quando aplicável. |
| `CanBePaidAfterDueDate` | `bool` | Indica se aceita pagamento após o vencimento. |
| `PixTransactionID` | `string` | Código da transação Pix vinculada, quando paga via Pix. |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |
| `DueDate` | `Date` | Data de vencimento atual (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original. |
| `PaymentDate` | `Date` | Data de compensação do pagamento no Asaas. |
| `CustomerPaymentDate` | `Date` | Data em que o cliente pagou a cobrança. |
| `InstallmentNumber` | `*int` | Número da parcela dentro de um parcelamento. |
| `ExternalReference` | `string` | Referência do pedido no seu sistema. |
| `Deleted` | `bool` | Indica se a cobrança foi removida. |
| `Anticipated` | `bool` | Indica se a cobrança já foi antecipada. |
| `Anticipable` | `bool` | Indica se a cobrança pode ser antecipada. |
| `CreditDate` | `Date` | Data de liberação do saldo na conta. |
| `ConfirmedDate` | `Date` | Data em que o pagamento foi confirmado. |
| `TransactionReceiptURL` | `string` | Link do comprovante da transação. |
| `DuplicatedPaymentID` | `string` | Código da cobrança original caso esta tenha sido gerada por duplicação. |
| `Discount` | `*PaymentDiscount` | Regra de desconto da cobrança. |
| `Fine` | `*PaymentFine` | Regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Regra de juros por atraso. |
| `PostalService` | `bool` | Indica envio do boleto pelos Correios. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure para autenticação do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código. Se receber ErrBadRequest, verifique se a cobrança ainda está em aberto.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
valor, _ := asaas.ParseMoney("150.00", asaas.BRL)
dataPag, _ := asaas.ParseDate("2027-02-10")
avisar := false
cob, _, err := client.Payments.Lean.ReceiveInCash(ctx, "pay_080225913252", asaas.PaymentReceiveInCash{
	PaymentDate:    &dataPag,
	Value:          &valor,
	NotifyCustomer: &avisar,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.Status)
```

### LeanPayments.Refund

Estorna total ou parcialmente uma cobrança usando o endpoint enxuto. Atenção: movimenta dinheiro devolvendo o valor ao cliente e não pode ser desfeito depois de processado. Nunca é repetida automaticamente.

**Quando usar:** Para estornar uma cobrança paga recebendo resposta JSON reduzida.

**Rota da API:** `POST /v3/lean/payments/{id}/refund`

```go
func (s *LeanPaymentsService) Refund(ctx context.Context, id string, in PaymentRefundRequest) (LeanPayment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança a estornar. |
| `in.Value` | `*Money` | Não | Valor parcial a estornar em reais. Deixe vazio para estornar o valor total. |
| `in.Description` | `*string` | Não | Motivo do estorno para registro histórico. |
| `in.SplitRefunds.ID` | `string` | Sim | Código do split a reverter (obrigatório). |
| `in.SplitRefunds.Value` | `Money` | Sim | Valor em reais a estornar desse split (obrigatório). |

**Retorno:** `(LeanPayment, *Response, error)`. Retorna a cobrança atualizada no formato resumido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("payment"). |
| `ID` | `string` | Código único da cobrança no Asaas. |
| `DateCreated` | `Date` | Data de criação da cobrança (AAAA-MM-DD). |
| `CustomerID` | `string` | Código do cliente dono da cobrança. |
| `SubscriptionID` | `string` | Código da assinatura que gerou a cobrança, quando houver. |
| `InstallmentID` | `string` | Código do parcelamento ao qual a cobrança pertence, quando houver. |
| `PaymentLinkID` | `string` | Código do link de pagamento que originou a cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido creditado após taxas. |
| `OriginalValue` | `*Money` | Valor original antes de juros ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso. |
| `Description` | `string` | Descrição da cobrança. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança. |
| `CreditCard` | `*CreditCardInfo` | Resumo do cartão usado no pagamento, quando aplicável. |
| `CanBePaidAfterDueDate` | `bool` | Indica se aceita pagamento após o vencimento. |
| `PixTransactionID` | `string` | Código da transação Pix vinculada, quando paga via Pix. |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |
| `DueDate` | `Date` | Data de vencimento atual (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original. |
| `PaymentDate` | `Date` | Data de compensação do pagamento no Asaas. |
| `CustomerPaymentDate` | `Date` | Data em que o cliente pagou a cobrança. |
| `InstallmentNumber` | `*int` | Número da parcela dentro de um parcelamento. |
| `ExternalReference` | `string` | Referência do pedido no seu sistema. |
| `Deleted` | `bool` | Indica se a cobrança foi removida. |
| `Anticipated` | `bool` | Indica se a cobrança já foi antecipada. |
| `Anticipable` | `bool` | Indica se a cobrança pode ser antecipada. |
| `CreditDate` | `Date` | Data de liberação do saldo na conta. |
| `ConfirmedDate` | `Date` | Data em que o pagamento foi confirmado. |
| `TransactionReceiptURL` | `string` | Link do comprovante da transação. |
| `DuplicatedPaymentID` | `string` | Código da cobrança original caso esta tenha sido gerada por duplicação. |
| `Discount` | `*PaymentDiscount` | Regra de desconto da cobrança. |
| `Fine` | `*PaymentFine` | Regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Regra de juros por atraso. |
| `PostalService` | `bool` | Indica envio do boleto pelos Correios. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure para autenticação do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira saldo e valor pago. Em erro de rede ou 5xx, consulte os estornos da cobrança antes de tentar novamente.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
parcial, _ := asaas.ParseMoney("50.00", asaas.BRL)
motivo := "Desconto combinado"
cob, _, err := client.Payments.Lean.Refund(ctx, "pay_080225913252", asaas.PaymentRefundRequest{
	Value:       &parcial,
	Description: &motivo,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.Status)
```

### LeanPayments.Restore

Recupera uma cobrança removida usando o endpoint enxuto. Nunca é repetida automaticamente.

**Quando usar:** Para restaurar uma cobrança removida recebendo resposta JSON reduzida.

**Rota da API:** `POST /v3/lean/payments/{id}/restore`

```go
func (s *LeanPaymentsService) Restore(ctx context.Context, id string) (LeanPayment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança removida. |

**Retorno:** `(LeanPayment, *Response, error)`. Retorna a cobrança restaurada no formato resumido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("payment"). |
| `ID` | `string` | Código único da cobrança no Asaas. |
| `DateCreated` | `Date` | Data de criação da cobrança (AAAA-MM-DD). |
| `CustomerID` | `string` | Código do cliente dono da cobrança. |
| `SubscriptionID` | `string` | Código da assinatura que gerou a cobrança, quando houver. |
| `InstallmentID` | `string` | Código do parcelamento ao qual a cobrança pertence, quando houver. |
| `PaymentLinkID` | `string` | Código do link de pagamento que originou a cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido creditado após taxas. |
| `OriginalValue` | `*Money` | Valor original antes de juros ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso. |
| `Description` | `string` | Descrição da cobrança. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança. |
| `CreditCard` | `*CreditCardInfo` | Resumo do cartão usado no pagamento, quando aplicável. |
| `CanBePaidAfterDueDate` | `bool` | Indica se aceita pagamento após o vencimento. |
| `PixTransactionID` | `string` | Código da transação Pix vinculada, quando paga via Pix. |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |
| `DueDate` | `Date` | Data de vencimento atual (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original. |
| `PaymentDate` | `Date` | Data de compensação do pagamento no Asaas. |
| `CustomerPaymentDate` | `Date` | Data em que o cliente pagou a cobrança. |
| `InstallmentNumber` | `*int` | Número da parcela dentro de um parcelamento. |
| `ExternalReference` | `string` | Referência do pedido no seu sistema. |
| `Deleted` | `bool` | Indica se a cobrança foi removida. |
| `Anticipated` | `bool` | Indica se a cobrança já foi antecipada. |
| `Anticipable` | `bool` | Indica se a cobrança pode ser antecipada. |
| `CreditDate` | `Date` | Data de liberação do saldo na conta. |
| `ConfirmedDate` | `Date` | Data em que o pagamento foi confirmado. |
| `TransactionReceiptURL` | `string` | Link do comprovante da transação. |
| `DuplicatedPaymentID` | `string` | Código da cobrança original caso esta tenha sido gerada por duplicação. |
| `Discount` | `*PaymentDiscount` | Regra de desconto da cobrança. |
| `Fine` | `*PaymentFine` | Regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Regra de juros por atraso. |
| `PostalService` | `bool` | Indica envio do boleto pelos Correios. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure para autenticação do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código. Se receber ErrBadRequest, verifique se a cobrança já está ativa.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
res, _, err := client.Payments.Lean.Restore(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### LeanPayments.UndoReceivedInCash

Desfaz o recebimento em dinheiro de uma cobrança usando o endpoint enxuto. Nunca é repetida automaticamente.

**Quando usar:** Para desfazer baixa em dinheiro recebendo resposta JSON reduzida.

**Rota da API:** `POST /v3/lean/payments/{id}/undoReceivedInCash`

```go
func (s *LeanPaymentsService) UndoReceivedInCash(ctx context.Context, id string) (LeanPayment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança. |

**Retorno:** `(LeanPayment, *Response, error)`. Retorna a cobrança reaberta no formato resumido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("payment"). |
| `ID` | `string` | Código único da cobrança no Asaas. |
| `DateCreated` | `Date` | Data de criação da cobrança (AAAA-MM-DD). |
| `CustomerID` | `string` | Código do cliente dono da cobrança. |
| `SubscriptionID` | `string` | Código da assinatura que gerou a cobrança, quando houver. |
| `InstallmentID` | `string` | Código do parcelamento ao qual a cobrança pertence, quando houver. |
| `PaymentLinkID` | `string` | Código do link de pagamento que originou a cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido creditado após taxas. |
| `OriginalValue` | `*Money` | Valor original antes de juros ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso. |
| `Description` | `string` | Descrição da cobrança. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança. |
| `CreditCard` | `*CreditCardInfo` | Resumo do cartão usado no pagamento, quando aplicável. |
| `CanBePaidAfterDueDate` | `bool` | Indica se aceita pagamento após o vencimento. |
| `PixTransactionID` | `string` | Código da transação Pix vinculada, quando paga via Pix. |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |
| `DueDate` | `Date` | Data de vencimento atual (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original. |
| `PaymentDate` | `Date` | Data de compensação do pagamento no Asaas. |
| `CustomerPaymentDate` | `Date` | Data em que o cliente pagou a cobrança. |
| `InstallmentNumber` | `*int` | Número da parcela dentro de um parcelamento. |
| `ExternalReference` | `string` | Referência do pedido no seu sistema. |
| `Deleted` | `bool` | Indica se a cobrança foi removida. |
| `Anticipated` | `bool` | Indica se a cobrança já foi antecipada. |
| `Anticipable` | `bool` | Indica se a cobrança pode ser antecipada. |
| `CreditDate` | `Date` | Data de liberação do saldo na conta. |
| `ConfirmedDate` | `Date` | Data em que o pagamento foi confirmado. |
| `TransactionReceiptURL` | `string` | Link do comprovante da transação. |
| `DuplicatedPaymentID` | `string` | Código da cobrança original caso esta tenha sido gerada por duplicação. |
| `Discount` | `*PaymentDiscount` | Regra de desconto da cobrança. |
| `Fine` | `*PaymentFine` | Regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Regra de juros por atraso. |
| `PostalService` | `bool` | Indica envio do boleto pelos Correios. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure para autenticação do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código. Se receber ErrBadRequest, confirme se a cobrança foi baixada em dinheiro.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
res, _, err := client.Payments.Lean.UndoReceivedInCash(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### LeanPayments.Update

Altera uma cobrança existente devolvendo a resposta enxuta. Pode avisar o cliente final se as notificações dele estiverem ativas. Nunca é repetida automaticamente.

**Quando usar:** Para atualizar uma cobrança em aberto recebendo resposta JSON reduzida.

**Rota da API:** `PUT /v3/lean/payments/{id}`

```go
func (s *LeanPaymentsService) Update(ctx context.Context, id string, in PaymentUpdate) (LeanPayment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança a alterar. |
| `in.BillingType` | `BillingType` | Sim | Novo meio de pagamento da cobrança. |
| `in.Value` | `Money` | Sim | Novo valor em reais. |
| `in.DueDate` | `Date` | Sim | Nova data de vencimento (AAAA-MM-DD). |
| `in.Description` | `*string` | Não | Nova descrição da cobrança. |
| `in.DaysAfterDueDateToRegistrationCancellation` | `*int` | Não | Novo prazo em dias para cancelamento do boleto após o vencimento. |
| `in.ExternalReference` | `*string` | Não | Nova referência no seu sistema. |
| `in.Discount.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de desconto, conforme o campo Type. |
| `in.Discount.DueDateLimitDays` | `*int` | Não | Quantos dias antes do vencimento o desconto ainda vale (0 significa até o dia do vencimento). |
| `in.Discount.Type` | `*DiscountType` | Não | Define se o desconto é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Interest.Value` | `*Decimal` | Não | Percentual de juros ao mês aplicado sobre o valor em atraso. |
| `in.Fine.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de multa por atraso. |
| `in.Fine.Type` | `*FineType` | Não | Define se a multa é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.PostalService` | `*bool` | Não | Ativa ou desativa o envio pelos Correios. |
| `in.Split.WalletID` | `string` | Sim | Código da carteira Asaas que vai receber o repasse (obrigatório). |
| `in.Split.FixedValue` | `*Money` | Não | Valor fixo em reais a repassar por cobrança (use este ou PercentualValue). |
| `in.Split.PercentualValue` | `*Decimal` | Não | Percentual líquido a repassar para a carteira (use este ou FixedValue). |
| `in.Split.TotalFixedValue` | `*Money` | Não | Valor fixo total a dividir entre todas as parcelas de um parcelamento. |
| `in.Split.ExternalReference` | `*string` | Não | Identificador deste repasse no seu sistema. |
| `in.Split.Description` | `*string` | Não | Descrição livre do motivo deste repasse. |
| `in.Callback.SuccessURL` | `string` | Sim | Endereço (URL) do seu site para onde o cliente é levado após pagar. |
| `in.Callback.AutoRedirect` | `*bool` | Não | Quando true, redireciona o cliente automaticamente sem precisar clicar no botão da fatura. |

**Retorno:** `(LeanPayment, *Response, error)`. Retorna a cobrança atualizada no formato resumido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("payment"). |
| `ID` | `string` | Código único da cobrança no Asaas. |
| `DateCreated` | `Date` | Data de criação da cobrança (AAAA-MM-DD). |
| `CustomerID` | `string` | Código do cliente dono da cobrança. |
| `SubscriptionID` | `string` | Código da assinatura que gerou a cobrança, quando houver. |
| `InstallmentID` | `string` | Código do parcelamento ao qual a cobrança pertence, quando houver. |
| `PaymentLinkID` | `string` | Código do link de pagamento que originou a cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido creditado após taxas. |
| `OriginalValue` | `*Money` | Valor original antes de juros ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso. |
| `Description` | `string` | Descrição da cobrança. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança. |
| `CreditCard` | `*CreditCardInfo` | Resumo do cartão usado no pagamento, quando aplicável. |
| `CanBePaidAfterDueDate` | `bool` | Indica se aceita pagamento após o vencimento. |
| `PixTransactionID` | `string` | Código da transação Pix vinculada, quando paga via Pix. |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |
| `DueDate` | `Date` | Data de vencimento atual (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original. |
| `PaymentDate` | `Date` | Data de compensação do pagamento no Asaas. |
| `CustomerPaymentDate` | `Date` | Data em que o cliente pagou a cobrança. |
| `InstallmentNumber` | `*int` | Número da parcela dentro de um parcelamento. |
| `ExternalReference` | `string` | Referência do pedido no seu sistema. |
| `Deleted` | `bool` | Indica se a cobrança foi removida. |
| `Anticipated` | `bool` | Indica se a cobrança já foi antecipada. |
| `Anticipable` | `bool` | Indica se a cobrança pode ser antecipada. |
| `CreditDate` | `Date` | Data de liberação do saldo na conta. |
| `ConfirmedDate` | `Date` | Data em que o pagamento foi confirmado. |
| `TransactionReceiptURL` | `string` | Link do comprovante da transação. |
| `DuplicatedPaymentID` | `string` | Código da cobrança original caso esta tenha sido gerada por duplicação. |
| `Discount` | `*PaymentDiscount` | Regra de desconto da cobrança. |
| `Fine` | `*PaymentFine` | Regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Regra de juros por atraso. |
| `PostalService` | `bool` | Indica envio do boleto pelos Correios. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure para autenticação do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código. Se receber ErrBadRequest, verifique se a cobrança ainda está em aberto e corrija os campos.
- `ErrAmbiguousFileSource`: Indica UploadFile com Open e Reader definidos ao mesmo tempo; escolha apenas um.
- `ErrBadRequest`: Corresponde a HTTP 400. A requisição tem algum campo inválido ou regra de negócio violada; leia APIError.Errors para saber o que corrigir.
- `ErrConflict`: Corresponde a HTTP 409. Há conflito com o estado atual do recurso no Asaas.
- `ErrCurrencyMismatch`: Indica tentativa de somar, subtrair ou comparar valores Money de moedas diferentes.
- `ErrEmptyDate`: Retornado por ParseDate quando o texto está vazio, separando "não informado" de "mal formatado".
- `ErrEnvironmentMismatch`: Indica que o prefixo da chave da API ($aact_prod_ ou $aact_hmlg_) não bate com o ambiente escolhido em WithEnvironment.
- `ErrFileExists`: Indica que o arquivo de destino já existe e Overwrite está desativado.
- `ErrFileTooLarge`: Indica que o arquivo retornado no download ultrapassou o limite configurado em DownloadOptions.MaxBytes.
- `ErrForbidden`: Corresponde a HTTP 403. A conta ou chave não tem permissão para executar esta operação.
- `ErrInvalidAmount`: Indica texto monetário inválido ao chamar ParseMoney.
- `ErrInvalidContentType`: Indica cabeçalho Content-Type malformado no envio multipart.
- `ErrInvalidDate`: Indica que a data informada não é uma data real no formato AAAA-MM-DD. Corrija ano, mês ou dia antes de enviar.
- `ErrInvalidDecimal`: Indica que o texto não representa um número decimal válido.
- `ErrInvalidFieldName`: Indica nome de campo multipart vazio ou com caracteres de controle.
- `ErrInvalidFileName`: Indica nome de arquivo vazio ou inválido no envio multipart.
- `ErrInvalidSplit`: Indica tentativa de dividir um valor Money em zero ou número negativo de partes.
- `ErrInvalidWebhookToken`: Indica que o cabeçalho asaas-access-token do webhook está ausente, vazio ou não confere com o token configurado.
- `ErrMissingCredentials`: Indica que NewClientFromEnv não encontrou ASAAS_API_KEY nem uma opção WithAuth. Configure a chave antes de iniciar.
- `ErrMissingFileSource`: Indica UploadFile criado sem Open nem Reader definidos.
- `ErrNilLocation`: Indica que uma conversão de data exigia um fuso horário (time.Location) e recebeu nil.
- `ErrNoContent`: Indica que o servidor respondeu HTTP 204 sem corpo de arquivo para baixar.
- `ErrNoProgress`: Indica que o servidor respondeu HasMore=true com página vazia; o iterador interrompe para evitar laço infinito.
- `ErrNotFound`: Corresponde a HTTP 404. O código consultado não existe na conta selecionada.
- `ErrOverflow`: Indica que o valor ou resultado da operação ultrapassa o limite inteiro de 64 bits.
- `ErrRateLimited`: Corresponde a HTTP 429. O limite de chamadas por minuto foi atingido; aguarde APIError.RetryAfter antes de tentar novamente.
- `ErrResponseTooLarge`: Indica que o corpo da resposta ultrapassou o limite definido em WithMaxResponseBytes.
- `ErrSandboxOnly`: Indica tentativa de chamar um método de SandboxService usando um cliente apontado para produção (Production).
- `ErrServer`: Corresponde a erro HTTP 5xx no servidor do Asaas. Em operações de escrita, consulte o recurso antes de repetir para evitar duplicidade.
- `ErrSizeMismatch`: Indica que o arquivo enviado teve quantidade de bytes diferente da informada em UploadFile.Size.
- `ErrTooManyDecimals`: Indica que o valor tem mais casas decimais diferentes de zero do que a moeda aceita. O SDK nunca arredonda em silêncio.
- `ErrTooManyPages`: Indica que a iteração atingiu o teto de segurança MaxPages sem chegar ao fim da lista.
- `ErrTruncatedResponse`: Indica que a conexão encerrou antes de entregar todos os bytes anunciados em Content-Length.
- `ErrUnauthorized`: Corresponde a HTTP 401. A chave da API está ausente, expirada ou não pertence ao ambiente configurado.
- `ErrUnexpectedPartialContent`: Indica resposta HTTP 206 parcial inesperada em um download completo.
- `ErrUnknownCurrency`: Indica código de moeda não suportado pelo tipo Money.
- `ErrUnsafeFilename`: Indica que o nome do arquivo contém caracteres ou caminhos inseguros para gravação em disco.
- `ErrWebhookBodyTooLarge`: Indica que o JSON do webhook ultrapassou o limite de tamanho configurado no WebhookVerifier.
- `ErrWebhookPayloadMissing`: Indica que o evento do webhook não traz o objeto esperado (por exemplo, chamar Event.Payment() em um evento de transferência).

**Exemplo:**

```go
valor, _ := asaas.ParseMoney("175.00", asaas.BRL)
venc, _ := asaas.ParseDate("2027-02-20")
cob, _, err := client.Payments.Lean.Update(ctx, "pay_080225913252", asaas.PaymentUpdate{
	BillingType: asaas.BillingTypePix,
	Value:       valor,
	DueDate:     venc,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.DueDate)
```

