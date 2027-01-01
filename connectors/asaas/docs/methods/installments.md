# Installments (Asaas SDK para Go)

Criação, consulta, listagem de parcelas, carnê em PDF, atualização de splits, estorno e remoção de parcelamentos.

### Installments.All

Percorre automaticamente todas as páginas de parcelamentos da conta.

**Quando usar:** Para sincronizar todos os parcelamentos da conta com seu sistema de vendas.

**Rota da API:** `GET /v3/installments`

```go
func (s *InstallmentsService) All(ctx context.Context, opts ListOptions) iter.Seq2[Installment, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |

**Retorno:** `iter.Seq2[Installment, error]`. Retorna um iterador Go (iter.Seq2) sobre todos os parcelamentos.

**Erros para tratar:**

- `APIError`: Se receber ErrNoProgress ou ErrTooManyPages, ajuste MaxPages.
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
for item, err := range client.Installments.All(ctx, asaas.ListOptions{Limit: 20}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Installments.AllPayments

Percorre automaticamente todas as parcelas de um parcelamento.

**Quando usar:** Para percorrer todas as parcelas de um parcelamento sem controlar paginação.

**Rota da API:** `GET /v3/installments/{id}/payments`

```go
func (s *InstallmentsService) AllPayments(ctx context.Context, id string, opts InstallmentListPaymentsOptions) iter.Seq2[Payment, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do parcelamento. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Status` | `PaymentStatus` | Não | Situação atual do registro no seu ciclo de vida. |

**Retorno:** `iter.Seq2[Payment, error]`. Retorna um iterador Go (iter.Seq2) sobre as parcelas.

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código do parcelamento.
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
for item, err := range client.Installments.AllPayments(ctx, "inst_000001234567", asaas.InstallmentListPaymentsOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Installments.Create

Cria um novo parcelamento gerando todas as parcelas no Asaas. Atenção: se o cliente estiver com notificações ligadas, ele recebe os avisos das cobranças. Nunca é repetida automaticamente.

**Quando usar:** Para gerar uma venda parcelada em boleto, Pix ou fatura hospedada em uma única chamada.

**Rota da API:** `POST /v3/installments`

```go
func (s *InstallmentsService) Create(ctx context.Context, in InstallmentCreate) (Installment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.InstallmentCount` | `int` | Sim | Quantidade total de parcelas. |
| `in.Customer` | `string` | Sim | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `in.Value` | `*Money` | Não | Valor em reais da operação (ou código da opção selecionada). |
| `in.TotalValue` | `*Money` | Não | Valor bruto total em reais. |
| `in.BillingType` | `BillingType` | Sim | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `in.DueDate` | `Date` | Sim | Data de vencimento no formato AAAA-MM-DD. |
| `in.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.PostalService` | `*bool` | Não | Quando true, envia boletos impressos pelos Correios ao cliente. |
| `in.DaysAfterDueDateToRegistrationCancellation` | `*int` | Não | Quantidade de dias após o vencimento para cancelar automaticamente boletos não pagos. |
| `in.PaymentExternalReference` | `*string` | Não | Referência externa atribuída a cada parcela gerada pelo parcelamento. |
| `in.Discount.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de desconto, conforme o campo Type. |
| `in.Discount.DueDateLimitDays` | `*int` | Não | Quantos dias antes do vencimento o desconto ainda vale (0 significa até o dia do vencimento). |
| `in.Discount.Type` | `*DiscountType` | Não | Define se o desconto é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Interest.Value` | `*Decimal` | Não | Percentual de juros ao mês aplicado sobre o valor em atraso. |
| `in.Fine.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de multa por atraso. |
| `in.Fine.Type` | `*FineType` | Não | Define se a multa é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Splits.WalletID` | `string` | Sim | Código único da carteira Asaas usada em splits e transferências internas. |
| `in.Splits.FixedValue` | `*Money` | Não | Valor fixo em reais destinado ao repasse (split). |
| `in.Splits.PercentualValue` | `*Decimal` | Não | Percentual líquido destinado ao repasse (split). |
| `in.Splits.TotalFixedValue` | `*Money` | Não | Valor fixo total em reais dividido entre todas as parcelas. |
| `in.Splits.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Splits.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.Splits.InstallmentNumber` | `*int` | Não | Número específico da parcela dentro do parcelamento. |

**Retorno:** `(Installment, *Response, error)`. Retorna o parcelamento criado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NetValue` | `*Money` | Valor líquido em reais após descontar taxas. |
| `PaymentValue` | `*Money` | Valor individual de cada parcela em reais. |
| `InstallmentCount` | `int` | Quantidade total de parcelas. |
| `BillingType` | `BillingType` | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `PaymentDate` | `Date` | Data efetiva do pagamento (AAAA-MM-DD). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `ExpirationDay` | `int` | Dia do mês em que vencem as parcelas do parcelamento. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Customer` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `PaymentLink` | `string` | Código do link de pagamento que originou a cobrança ou parcelamento. |
| `CheckoutSession` | `string` | Código da sessão de checkout vinculada, quando houver. |
| `TransactionReceiptURL` | `string` | Link para visualizar ou baixar o comprovante da operação. |
| `Chargeback` | `*PaymentChargeback` | Detalhes da contestação de cartão vinculada, quando existir. |
| `CreditCard` | `*CreditCardInfo` | Dados ou configurações de cartão de crédito (limites, taxas ou dados do cartão). |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `Refunds` | `[]InstallmentRefund` | Histórico de estornos realizados no parcelamento. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure onde o titular confirma a compra no banco emissor. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira quantidade de parcelas, valor e vencimento. Em erro de rede ou 5xx, consulte List antes de repetir.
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
parcela, _ := asaas.ParseMoney("100.00", asaas.BRL)
venc, _ := asaas.ParseDate("2027-02-10")
inst, _, err := client.Installments.Create(ctx, asaas.InstallmentCreate{
	Customer:         "cus_000005401844",
	BillingType:      asaas.BillingTypeBoleto,
	InstallmentCount: 6,
	Value:            &parcela,
	DueDate:          venc,
})
if err != nil {
	return err
}
fmt.Println(inst.ID, inst.InstallmentCount)
```

### Installments.CreateWithCreditCard

Cria e processa imediatamente um parcelamento no cartão de crédito. Atenção: movimenta dinheiro no cartão do cliente, pode avisar o cliente final e não pode ser desfeito automaticamente. Nunca é repetida automaticamente.

**Quando usar:** Para cobrar uma venda parcelada diretamente no cartão de crédito (ou pré-autorizar).

**Rota da API:** `POST /v3/installments/`

```go
func (s *InstallmentsService) CreateWithCreditCard(ctx context.Context, in InstallmentCreateWithCreditCard) (Installment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.InstallmentCount` | `int` | Sim | Quantidade total de parcelas. |
| `in.Customer` | `string` | Sim | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `in.Value` | `*Money` | Não | Valor em reais da operação (ou código da opção selecionada). |
| `in.TotalValue` | `*Money` | Não | Valor bruto total em reais. |
| `in.BillingType` | `BillingType` | Sim | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `in.DueDate` | `Date` | Sim | Data de vencimento no formato AAAA-MM-DD. |
| `in.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.PostalService` | `*bool` | Não | Quando true, envia boletos impressos pelos Correios ao cliente. |
| `in.DaysAfterDueDateToRegistrationCancellation` | `*int` | Não | Quantidade de dias após o vencimento para cancelar automaticamente boletos não pagos. |
| `in.PaymentExternalReference` | `*string` | Não | Referência externa atribuída a cada parcela gerada pelo parcelamento. |
| `in.Discount.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de desconto, conforme o campo Type. |
| `in.Discount.DueDateLimitDays` | `*int` | Não | Quantos dias antes do vencimento o desconto ainda vale (0 significa até o dia do vencimento). |
| `in.Discount.Type` | `*DiscountType` | Não | Define se o desconto é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Interest.Value` | `*Decimal` | Não | Percentual de juros ao mês aplicado sobre o valor em atraso. |
| `in.Fine.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de multa por atraso. |
| `in.Fine.Type` | `*FineType` | Não | Define se a multa é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Splits.WalletID` | `string` | Sim | Código único da carteira Asaas usada em splits e transferências internas. |
| `in.Splits.FixedValue` | `*Money` | Não | Valor fixo em reais destinado ao repasse (split). |
| `in.Splits.PercentualValue` | `*Decimal` | Não | Percentual líquido destinado ao repasse (split). |
| `in.Splits.TotalFixedValue` | `*Money` | Não | Valor fixo total em reais dividido entre todas as parcelas. |
| `in.Splits.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Splits.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.Splits.InstallmentNumber` | `*int` | Não | Número específico da parcela dentro do parcelamento. |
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
| `in.CreditCardToken` | `*string` | Não | Token reutilizável do cartão gerado pelo Asaas para cobranças futuras. |
| `in.AuthorizeOnly` | `*bool` | Não | Quando true, apenas pré-autoriza o limite no cartão sem capturar imediatamente. |
| `in.RemoteIP` | `string` | Sim | Endereço IP do comprador no momento da transação, exigido pelo antifraude. |
| `in.ThreeDSecure.CallbackURL` | `string` | Sim | URL para onde o comprador volta após concluir o desafio 3D Secure (3DS2). |
| `in.DeviceInfo.ColorDepth` | `int` | Sim | Profundidade de cor da tela do comprador em bits (por exemplo, 24). |
| `in.DeviceInfo.ScreenHeight` | `int` | Sim | Altura da tela do navegador do comprador em pixels. |
| `in.DeviceInfo.ScreenWidth` | `int` | Sim | Largura da tela do navegador do comprador em pixels. |
| `in.DeviceInfo.TimeZoneOffset` | `int` | Sim | Diferença de fuso horário do navegador do comprador em horas. |
| `in.DeviceInfo.Language` | `string` | Sim | Idioma do navegador do comprador (por exemplo, "pt-BR"). |
| `in.DeviceInfo.UserAgent` | `string` | Sim | Texto User-Agent do navegador do comprador para análise 3D Secure. |
| `in.DeviceInfo.RemoteIP` | `string` | Sim | Endereço IP do comprador no momento da transação, exigido pelo antifraude. |

**Retorno:** `(Installment, *Response, error)`. Retorna o parcelamento processado no cartão.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NetValue` | `*Money` | Valor líquido em reais após descontar taxas. |
| `PaymentValue` | `*Money` | Valor individual de cada parcela em reais. |
| `InstallmentCount` | `int` | Quantidade total de parcelas. |
| `BillingType` | `BillingType` | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `PaymentDate` | `Date` | Data efetiva do pagamento (AAAA-MM-DD). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `ExpirationDay` | `int` | Dia do mês em que vencem as parcelas do parcelamento. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Customer` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `PaymentLink` | `string` | Código do link de pagamento que originou a cobrança ou parcelamento. |
| `CheckoutSession` | `string` | Código da sessão de checkout vinculada, quando houver. |
| `TransactionReceiptURL` | `string` | Link para visualizar ou baixar o comprovante da operação. |
| `Chargeback` | `*PaymentChargeback` | Detalhes da contestação de cartão vinculada, quando existir. |
| `CreditCard` | `*CreditCardInfo` | Dados ou configurações de cartão de crédito (limites, taxas ou dados do cartão). |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `Refunds` | `[]InstallmentRefund` | Histórico de estornos realizados no parcelamento. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure onde o titular confirma a compra no banco emissor. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, verifique os dados do cartão ou motivo da recusa. Em erro de rede ou 5xx, consulte List antes de repetir.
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
parcela, _ := asaas.ParseMoney("100.00", asaas.BRL)
venc, _ := asaas.ParseDate("2027-02-10")
token := "tok_card_exemplo"
inst, _, err := client.Installments.CreateWithCreditCard(ctx, asaas.InstallmentCreateWithCreditCard{
	Customer:         "cus_000005401844",
	BillingType:      asaas.BillingTypeCreditCard,
	InstallmentCount: 3,
	Value:            &parcela,
	DueDate:          venc,
	CreditCardToken:  &token,
	RemoteIP:         "198.51.100.10",
})
if err != nil {
	return err
}
fmt.Println(inst.ID)
```

### Installments.Delete

Remove um parcelamento e cancela suas parcelas pendentes. Nunca é repetida automaticamente.

**Quando usar:** Para remover um parcelamento e cancelar as parcelas em aberto.

**Rota da API:** `DELETE /v3/installments/{id}`

```go
func (s *InstallmentsService) Delete(ctx context.Context, id string) (InstallmentDeleteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do parcelamento a remover. |

**Retorno:** `(InstallmentDeleteResult, *Response, error)`. Retorna confirmação da remoção do parcelamento.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound ou ErrBadRequest, verifique o estado atual com Get.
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
res, _, err := client.Installments.Delete(ctx, "inst_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Installments.DeletePayments

Cancela todas as parcelas ainda pendentes ou vencidas de um parcelamento, preservando as já pagas. Nunca é repetida automaticamente.

**Quando usar:** Para cancelar somente as parcelas pendentes ou vencidas mantendo as parcelas já pagas intactas.

**Rota da API:** `DELETE /v3/installments/{id}/payments`

```go
func (s *InstallmentsService) DeletePayments(ctx context.Context, id string) (InstallmentDeletePaymentsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do parcelamento. |

**Retorno:** `(InstallmentDeletePaymentsResult, *Response, error)`. Retorna a lista de parcelas removidas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `DeletedPayments` | `[]InstallmentPaymentDeleted` | Lista das parcelas individuais que foram canceladas. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código do parcelamento.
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
res, _, err := client.Installments.DeletePayments(ctx, "inst_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Installments.Get

Consulta os detalhes de um parcelamento pelo código dele.

**Quando usar:** Para consultar resumo, valor total, quantidade de parcelas e estornos de um parcelamento.

**Rota da API:** `GET /v3/installments/{id}`

```go
func (s *InstallmentsService) Get(ctx context.Context, id string) (Installment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único do parcelamento no Asaas. |

**Retorno:** `(Installment, *Response, error)`. Retorna quantidade de parcelas, valor total, valor de cada parcela e dados da cobrança.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NetValue` | `*Money` | Valor líquido em reais após descontar taxas. |
| `PaymentValue` | `*Money` | Valor individual de cada parcela em reais. |
| `InstallmentCount` | `int` | Quantidade total de parcelas. |
| `BillingType` | `BillingType` | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `PaymentDate` | `Date` | Data efetiva do pagamento (AAAA-MM-DD). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `ExpirationDay` | `int` | Dia do mês em que vencem as parcelas do parcelamento. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Customer` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `PaymentLink` | `string` | Código do link de pagamento que originou a cobrança ou parcelamento. |
| `CheckoutSession` | `string` | Código da sessão de checkout vinculada, quando houver. |
| `TransactionReceiptURL` | `string` | Link para visualizar ou baixar o comprovante da operação. |
| `Chargeback` | `*PaymentChargeback` | Detalhes da contestação de cartão vinculada, quando existir. |
| `CreditCard` | `*CreditCardInfo` | Dados ou configurações de cartão de crédito (limites, taxas ou dados do cartão). |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `Refunds` | `[]InstallmentRefund` | Histórico de estornos realizados no parcelamento. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure onde o titular confirma a compra no banco emissor. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código do parcelamento.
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
res, _, err := client.Installments.Get(ctx, "inst_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Installments.List

Lista em páginas os parcelamentos cadastrados na conta.

**Quando usar:** Para exibir em páginas os parcelamentos cadastrados na conta.

**Rota da API:** `GET /v3/installments`

```go
func (s *InstallmentsService) List(ctx context.Context, opts ListOptions) (Page[Installment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |

**Retorno:** `(Page[Installment], *Response, error)`. Retorna uma página de parcelamentos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrUnauthorized, verifique a chave da API.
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
page, _, err := client.Installments.List(ctx, asaas.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Installments.ListPayments

Lista em páginas as cobranças individuais (parcelas) que pertencem a um parcelamento.

**Quando usar:** Para listar em páginas as cobranças individuais de cada parcela de um parcelamento.

**Rota da API:** `GET /v3/installments/{id}/payments`

```go
func (s *InstallmentsService) ListPayments(ctx context.Context, id string, opts InstallmentListPaymentsOptions) (Page[Payment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do parcelamento. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Status` | `PaymentStatus` | Não | Situação atual do registro no seu ciclo de vida. |

**Retorno:** `(Page[Payment], *Response, error)`. Retorna uma página com as cobranças (Payment) das parcelas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código do parcelamento.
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
page, _, err := client.Installments.ListPayments(ctx, "inst_000001234567", asaas.InstallmentListPaymentsOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Installments.PaymentBook

Baixa o carnê de boletos do parcelamento em PDF gravando diretamente em um io.Writer, sem carregar o arquivo inteiro na memória.

**Quando usar:** Para entregar o carnê em PDF direto na resposta HTTP do seu servidor sem gravar arquivo temporário.

**Rota da API:** `GET /v3/installments/{id}/paymentBook`

```go
func (s *InstallmentsService) PaymentBook(ctx context.Context, id string, opts InstallmentPaymentBookOptions, dst io.Writer) (DownloadMetadata, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do parcelamento. |
| `opts.Sort` | `string` | Não | Campo usado para ordenar o resultado (por exemplo, "dueDate"). |
| `opts.Order` | `string` | Não | Direção da ordenação: "asc" (crescente) ou "desc" (decrescente). |
| `opts.Download.MaxBytes` | `int64` | Não | Limite máximo de bytes aceitos no download (padrão 50 MiB). |
| `opts.Download.Overwrite` | `bool` | Não | Quando true, permite sobrescrever um arquivo já existente no destino. |
| `dst` | `io.Writer` | Sim | Destino (io.Writer) onde os bytes do PDF serão gravados. |

**Retorno:** `(DownloadMetadata, *Response, error)`. Retorna DownloadMetadata com total de bytes, ContentType e nome de arquivo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BytesWritten` | `int64` | Total de bytes gravados no destino. |
| `ContentType` | `string` | Tipo MIME do arquivo retornado pelo servidor (por exemplo, application/pdf). |
| `Filename` | `string` | Nome de arquivo validado extraído da resposta. |

**Erros para tratar:**

- `APIError`: Se receber ErrFileTooLarge, aumente MaxBytes. Se receber ErrNotFound, confira o código do parcelamento.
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
var buf bytes.Buffer
meta, _, err := client.Installments.PaymentBook(ctx, "inst_000001234567", asaas.InstallmentPaymentBookOptions{
	Sort: "dueDate",
}, &buf)
if err != nil {
	return err
}
fmt.Println(meta.Filename, meta.BytesWritten)
```

### Installments.Refund

Estorna total ou parcialmente um parcelamento pago. Atenção: movimenta dinheiro devolvendo o valor ao cliente final e não pode ser desfeito após concluído. Nunca é repetida automaticamente.

**Quando usar:** Para devolver ao cliente o valor total ou parcial de um parcelamento já pago.

**Rota da API:** `POST /v3/installments/{id}/refund`

```go
func (s *InstallmentsService) Refund(ctx context.Context, id string, in InstallmentRefundRequest) (Installment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do parcelamento a estornar. |
| `in.Value` | `*Money` | Não | Valor em reais da operação (ou código da opção selecionada). |

**Retorno:** `(Installment, *Response, error)`. Retorna o parcelamento atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NetValue` | `*Money` | Valor líquido em reais após descontar taxas. |
| `PaymentValue` | `*Money` | Valor individual de cada parcela em reais. |
| `InstallmentCount` | `int` | Quantidade total de parcelas. |
| `BillingType` | `BillingType` | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `PaymentDate` | `Date` | Data efetiva do pagamento (AAAA-MM-DD). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `ExpirationDay` | `int` | Dia do mês em que vencem as parcelas do parcelamento. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Customer` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `PaymentLink` | `string` | Código do link de pagamento que originou a cobrança ou parcelamento. |
| `CheckoutSession` | `string` | Código da sessão de checkout vinculada, quando houver. |
| `TransactionReceiptURL` | `string` | Link para visualizar ou baixar o comprovante da operação. |
| `Chargeback` | `*PaymentChargeback` | Detalhes da contestação de cartão vinculada, quando existir. |
| `CreditCard` | `*CreditCardInfo` | Dados ou configurações de cartão de crédito (limites, taxas ou dados do cartão). |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `Refunds` | `[]InstallmentRefund` | Histórico de estornos realizados no parcelamento. |
| `ThreeDSecureChallengeURL` | `string` | URL de desafio 3D Secure onde o titular confirma a compra no banco emissor. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira saldo e valor elegível para estorno. Em erro de rede ou 5xx, consulte Get antes de repetir.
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
parcial, _ := asaas.ParseMoney("100.00", asaas.BRL)
inst, _, err := client.Installments.Refund(ctx, "inst_000001234567", asaas.InstallmentRefundRequest{
	Value: &parcial,
})
if err != nil {
	return err
}
fmt.Println(inst.ID)
```

### Installments.SavePaymentBook

Baixa o carnê de boletos do parcelamento em PDF e salva de forma atômica no caminho de arquivo informado no disco.

**Quando usar:** Para baixar e salvar o carnê de boletos em PDF diretamente no disco local.

**Rota da API:** `GET /v3/installments/{id}/paymentBook`

```go
func (s *InstallmentsService) SavePaymentBook(ctx context.Context, id string, opts InstallmentPaymentBookOptions, destPath string) (DownloadMetadata, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do parcelamento. |
| `opts.Sort` | `string` | Não | Campo usado para ordenar o resultado (por exemplo, "dueDate"). |
| `opts.Order` | `string` | Não | Direção da ordenação: "asc" (crescente) ou "desc" (decrescente). |
| `opts.Download.MaxBytes` | `int64` | Não | Limite máximo de bytes aceitos no download (padrão 50 MiB). |
| `opts.Download.Overwrite` | `bool` | Não | Quando true, permite sobrescrever um arquivo já existente no destino. |
| `destPath` | `string` | Sim | Caminho local do arquivo PDF a gravar. |

**Retorno:** `(DownloadMetadata, *Response, error)`. Retorna DownloadMetadata do arquivo salvo.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BytesWritten` | `int64` | Total de bytes gravados no destino. |
| `ContentType` | `string` | Tipo MIME do arquivo retornado pelo servidor (por exemplo, application/pdf). |
| `Filename` | `string` | Nome de arquivo validado extraído da resposta. |

**Erros para tratar:**

- `APIError`: Se receber ErrFileExists, informe Overwrite: true ou escolha outro caminho.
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
meta, _, err := client.Installments.SavePaymentBook(ctx, "inst_000001234567", asaas.InstallmentPaymentBookOptions{
	Sort: "dueDate",
}, "carne.pdf")
if err != nil {
	return err
}
fmt.Println(meta.Filename, meta.BytesWritten)
```

### Installments.UpdateSplits

Substitui a configuração de divisão (split) das parcelas futuras de um parcelamento. Nunca é repetida automaticamente.

**Quando usar:** Para alterar a divisão de valores das parcelas futuras de um parcelamento já criado.

**Rota da API:** `PUT /v3/installments/{id}/splits`

```go
func (s *InstallmentsService) UpdateSplits(ctx context.Context, id string, in InstallmentUpdateSplitsRequest) (InstallmentUpdateSplitsResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código do parcelamento. |
| `in.Splits.WalletID` | `string` | Sim | Código único da carteira Asaas usada em splits e transferências internas. |
| `in.Splits.FixedValue` | `*Money` | Não | Valor fixo em reais destinado ao repasse (split). |
| `in.Splits.PercentualValue` | `*Decimal` | Não | Percentual líquido destinado ao repasse (split). |
| `in.Splits.TotalFixedValue` | `*Money` | Não | Valor fixo total em reais dividido entre todas as parcelas. |
| `in.Splits.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Splits.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.Splits.InstallmentNumber` | `*int` | Não | Número específico da parcela dentro do parcelamento. |

**Retorno:** `(InstallmentUpdateSplitsResult, *Response, error)`. Retorna as novas regras de split aplicadas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Splits` | `[]InstallmentSplit` | Lista de regras de divisão (split) enviadas na criação ou atualização. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, verifique os walletIds e se a soma dos valores não ultrapassa o valor da parcela.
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
pct, _ := asaas.ParseDecimal("10")
res, _, err := client.Installments.UpdateSplits(ctx, "inst_000001234567", asaas.InstallmentUpdateSplitsRequest{
	Splits: []asaas.InstallmentSplitRequest{{
		WalletID:        "wal_000001234567",
		PercentualValue: &pct,
	}},
})
if err != nil {
	return err
}
fmt.Println(len(res.Splits))
```

