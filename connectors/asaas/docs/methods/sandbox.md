# Sandbox (Asaas SDK para Go)

Ações exclusivas do ambiente de testes (Sandbox) para simular aprovação de conta, confirmação de pagamento, vencimento, chargeback e estorno. Nunca funciona em produção (retorna ErrSandboxOnly).

### Sandbox.ApproveAccount

Aprova imediatamente a conta de testes no Sandbox para liberar todos os recursos durante o desenvolvimento.

**Quando usar:** Ao criar uma conta de testes no Sandbox, para aprová-la na hora e liberar todos os recursos.

**Rota da API:** `POST /v3/sandbox/myAccount/approve`

```go
func (s *SandboxService) ApproveAccount(ctx context.Context) (MyAccountStatus, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |

**Retorno:** `(MyAccountStatus, *Response, error)`. Retorna o novo status aprovado da conta Sandbox.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `CommercialInfo` | `string` | Situação da aprovação dos dados comerciais da conta. |
| `BankAccountInfo` | `string` | Situação da aprovação dos dados bancários da conta. |
| `Documentation` | `string` | Situação da aprovação dos documentos de verificação da conta. |
| `General` | `string` | Situação geral de aprovação da conta no Asaas. |
| `BacenAccountOpeningPermission` | `string` | Situação da consulta no serviço BC Protege+. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, troque o cliente para WithEnvironment(Sandbox).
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
res, _, err := client.Sandbox.ApproveAccount(ctx)
if err != nil {
	return err
}
fmt.Println(res)
```

### Sandbox.ConfirmPayment

Simula o pagamento e a confirmação imediata de uma cobrança em aberto no Sandbox, disparando os webhooks de teste correspondentes.

**Quando usar:** Em testes automatizados no Sandbox, para simular o pagamento de um boleto ou Pix sem esperar compensação.

**Rota da API:** `POST /v3/sandbox/payment/{id}/confirm`

```go
func (s *SandboxService) ConfirmPayment(ctx context.Context, paymentID string) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `paymentID` | `string` | Sim | Código da cobrança no Sandbox a marcar como paga. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança confirmada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API (sempre "payment"). |
| `ID` | `string` | Código único da cobrança no Asaas (por exemplo, pay_080225913252). |
| `DateCreated` | `Date` | Data em que a cobrança foi criada (AAAA-MM-DD). |
| `Customer` | `string` | Código do cliente vinculado à cobrança. |
| `Subscription` | `string` | Código da assinatura que gerou esta cobrança, quando recorrente. |
| `Installment` | `string` | Código do parcelamento ao qual esta parcela pertence, quando parcelada. |
| `CheckoutSession` | `string` | Código da sessão de checkout que originou a cobrança, quando houver. |
| `PaymentLink` | `string` | Código do link de pagamento que gerou esta cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido que entra na sua conta após descontar taxas do Asaas. |
| `OriginalValue` | `*Money` | Valor original antes de acréscimos de juros, multa ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso no pagamento. |
| `Description` | `string` | Descrição da cobrança exibida na fatura do cliente. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança (boleto, cartão, Pix ou escolha do cliente). |
| `CreditCard` | `*CreditCardInfo` | Dados resumidos do cartão usado (últimos dígitos, bandeira e token), quando paga no cartão. |
| `CanBePaidAfterDueDate` | `bool` | Indica se a cobrança ainda aceita pagamento após a data de vencimento. |
| `PixTransaction` | `string` | Código da transação Pix vinculada ao pagamento, quando paga via Pix. |
| `PixQrCodeID` | `string` | Código do QR Code Pix estático que originou a cobrança, quando houver. |
| `Status` | `PaymentStatus` | Situação atual da cobrança (pendente, recebida, vencida, estornada, etc.). |
| `DueDate` | `Date` | Data de vencimento atual da cobrança (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original definida quando a cobrança foi criada. |
| `PaymentDate` | `Date` | Data em que o pagamento foi compensado no Asaas. |
| `ClientPaymentDate` | `Date` | Data em que o cliente final efetivamente realizou o pagamento. |
| `InstallmentNumber` | `*int` | Número desta parcela dentro de um parcelamento (por exemplo, 2 de 6). |
| `InvoiceURL` | `string` | Link público da fatura hospedada no Asaas para enviar ao cliente. |
| `InvoiceNumber` | `string` | Número sequencial da fatura gerado pelo Asaas. |
| `ExternalReference` | `string` | Código da cobrança ou do pedido no seu sistema interno. |
| `Deleted` | `bool` | Indica se a cobrança foi removida (exclusão lógica). |
| `Anticipated` | `bool` | Indica se o recebimento desta cobrança já foi antecipado. |
| `Anticipable` | `bool` | Indica se esta cobrança está elegível para antecipação. |
| `CreditDate` | `Date` | Data em que o valor líquido foi creditado no saldo disponível da conta. |
| `EstimatedCreditDate` | `Date` | Data prevista para o valor líquido cair no saldo disponível. |
| `TransactionReceiptURL` | `string` | Link para o comprovante de pagamento após a confirmação. |
| `NossoNumero` | `string` | Número de identificação do boleto no banco emissor. |
| `BankSlipURL` | `string` | Link direto para baixar ou imprimir o PDF do boleto bancário. |
| `Discount` | `*PaymentDiscount` | Configuração de desconto aplicado a esta cobrança. |
| `Fine` | `*PaymentFine` | Configuração de multa por atraso aplicada a esta cobrança. |
| `Interest` | `*PaymentInterest` | Configuração de juros mensais por atraso aplicada a esta cobrança. |
| `Split` | `[]PaymentSplit` | Lista de regras de divisão (split) configuradas nesta cobrança. |
| `PostalService` | `bool` | Indica se o boleto é enviado pelos Correios ao endereço do cliente. |
| `DaysAfterDueDateToRegistrationCancellation` | `*int` | Quantidade de dias após o vencimento para cancelar automaticamente o registro do boleto. |
| `Chargeback` | `*PaymentChargeback` | Detalhes da contestação no cartão, quando a cobrança sofreu chargeback. |
| `Escrow` | `*PaymentEscrow` | Detalhes da retenção em conta garantia, quando aplicável. |
| `Refunds` | `[]PaymentRefund` | Lista de estornos registrados nesta cobrança. |
| `ThreeDSecureChallengeURL` | `string` | URL de autenticação 3D Secure que o cliente precisa concluir no banco emissor do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, use um cliente Sandbox. Se receber ErrNotFound, confira o código da cobrança.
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
res, _, err := client.Sandbox.ConfirmPayment(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Sandbox.ConfirmRefund

Simula a confirmação de um estorno pendente no Sandbox.

**Quando usar:** Em testes no Sandbox, para simular a efetivação de um estorno pendente.

**Rota da API:** `POST /v3/sandbox/payment/{id}/refund/confirm`

```go
func (s *SandboxService) ConfirmRefund(ctx context.Context, paymentID string) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `paymentID` | `string` | Sim | Código da cobrança no Sandbox. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança com o estorno confirmado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API (sempre "payment"). |
| `ID` | `string` | Código único da cobrança no Asaas (por exemplo, pay_080225913252). |
| `DateCreated` | `Date` | Data em que a cobrança foi criada (AAAA-MM-DD). |
| `Customer` | `string` | Código do cliente vinculado à cobrança. |
| `Subscription` | `string` | Código da assinatura que gerou esta cobrança, quando recorrente. |
| `Installment` | `string` | Código do parcelamento ao qual esta parcela pertence, quando parcelada. |
| `CheckoutSession` | `string` | Código da sessão de checkout que originou a cobrança, quando houver. |
| `PaymentLink` | `string` | Código do link de pagamento que gerou esta cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido que entra na sua conta após descontar taxas do Asaas. |
| `OriginalValue` | `*Money` | Valor original antes de acréscimos de juros, multa ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso no pagamento. |
| `Description` | `string` | Descrição da cobrança exibida na fatura do cliente. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança (boleto, cartão, Pix ou escolha do cliente). |
| `CreditCard` | `*CreditCardInfo` | Dados resumidos do cartão usado (últimos dígitos, bandeira e token), quando paga no cartão. |
| `CanBePaidAfterDueDate` | `bool` | Indica se a cobrança ainda aceita pagamento após a data de vencimento. |
| `PixTransaction` | `string` | Código da transação Pix vinculada ao pagamento, quando paga via Pix. |
| `PixQrCodeID` | `string` | Código do QR Code Pix estático que originou a cobrança, quando houver. |
| `Status` | `PaymentStatus` | Situação atual da cobrança (pendente, recebida, vencida, estornada, etc.). |
| `DueDate` | `Date` | Data de vencimento atual da cobrança (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original definida quando a cobrança foi criada. |
| `PaymentDate` | `Date` | Data em que o pagamento foi compensado no Asaas. |
| `ClientPaymentDate` | `Date` | Data em que o cliente final efetivamente realizou o pagamento. |
| `InstallmentNumber` | `*int` | Número desta parcela dentro de um parcelamento (por exemplo, 2 de 6). |
| `InvoiceURL` | `string` | Link público da fatura hospedada no Asaas para enviar ao cliente. |
| `InvoiceNumber` | `string` | Número sequencial da fatura gerado pelo Asaas. |
| `ExternalReference` | `string` | Código da cobrança ou do pedido no seu sistema interno. |
| `Deleted` | `bool` | Indica se a cobrança foi removida (exclusão lógica). |
| `Anticipated` | `bool` | Indica se o recebimento desta cobrança já foi antecipado. |
| `Anticipable` | `bool` | Indica se esta cobrança está elegível para antecipação. |
| `CreditDate` | `Date` | Data em que o valor líquido foi creditado no saldo disponível da conta. |
| `EstimatedCreditDate` | `Date` | Data prevista para o valor líquido cair no saldo disponível. |
| `TransactionReceiptURL` | `string` | Link para o comprovante de pagamento após a confirmação. |
| `NossoNumero` | `string` | Número de identificação do boleto no banco emissor. |
| `BankSlipURL` | `string` | Link direto para baixar ou imprimir o PDF do boleto bancário. |
| `Discount` | `*PaymentDiscount` | Configuração de desconto aplicado a esta cobrança. |
| `Fine` | `*PaymentFine` | Configuração de multa por atraso aplicada a esta cobrança. |
| `Interest` | `*PaymentInterest` | Configuração de juros mensais por atraso aplicada a esta cobrança. |
| `Split` | `[]PaymentSplit` | Lista de regras de divisão (split) configuradas nesta cobrança. |
| `PostalService` | `bool` | Indica se o boleto é enviado pelos Correios ao endereço do cliente. |
| `DaysAfterDueDateToRegistrationCancellation` | `*int` | Quantidade de dias após o vencimento para cancelar automaticamente o registro do boleto. |
| `Chargeback` | `*PaymentChargeback` | Detalhes da contestação no cartão, quando a cobrança sofreu chargeback. |
| `Escrow` | `*PaymentEscrow` | Detalhes da retenção em conta garantia, quando aplicável. |
| `Refunds` | `[]PaymentRefund` | Lista de estornos registrados nesta cobrança. |
| `ThreeDSecureChallengeURL` | `string` | URL de autenticação 3D Secure que o cliente precisa concluir no banco emissor do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, use um cliente Sandbox.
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
res, _, err := client.Sandbox.ConfirmRefund(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Sandbox.FailRefund

Simula a falha de um estorno pendente no Sandbox para testar tratamento de erro.

**Quando usar:** Em testes no Sandbox, para validar o tratamento de erro quando um estorno falha.

**Rota da API:** `POST /v3/sandbox/payment/{id}/refund/fail`

```go
func (s *SandboxService) FailRefund(ctx context.Context, paymentID string) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `paymentID` | `string` | Sim | Código da cobrança no Sandbox. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança com o estorno falho.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API (sempre "payment"). |
| `ID` | `string` | Código único da cobrança no Asaas (por exemplo, pay_080225913252). |
| `DateCreated` | `Date` | Data em que a cobrança foi criada (AAAA-MM-DD). |
| `Customer` | `string` | Código do cliente vinculado à cobrança. |
| `Subscription` | `string` | Código da assinatura que gerou esta cobrança, quando recorrente. |
| `Installment` | `string` | Código do parcelamento ao qual esta parcela pertence, quando parcelada. |
| `CheckoutSession` | `string` | Código da sessão de checkout que originou a cobrança, quando houver. |
| `PaymentLink` | `string` | Código do link de pagamento que gerou esta cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido que entra na sua conta após descontar taxas do Asaas. |
| `OriginalValue` | `*Money` | Valor original antes de acréscimos de juros, multa ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso no pagamento. |
| `Description` | `string` | Descrição da cobrança exibida na fatura do cliente. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança (boleto, cartão, Pix ou escolha do cliente). |
| `CreditCard` | `*CreditCardInfo` | Dados resumidos do cartão usado (últimos dígitos, bandeira e token), quando paga no cartão. |
| `CanBePaidAfterDueDate` | `bool` | Indica se a cobrança ainda aceita pagamento após a data de vencimento. |
| `PixTransaction` | `string` | Código da transação Pix vinculada ao pagamento, quando paga via Pix. |
| `PixQrCodeID` | `string` | Código do QR Code Pix estático que originou a cobrança, quando houver. |
| `Status` | `PaymentStatus` | Situação atual da cobrança (pendente, recebida, vencida, estornada, etc.). |
| `DueDate` | `Date` | Data de vencimento atual da cobrança (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original definida quando a cobrança foi criada. |
| `PaymentDate` | `Date` | Data em que o pagamento foi compensado no Asaas. |
| `ClientPaymentDate` | `Date` | Data em que o cliente final efetivamente realizou o pagamento. |
| `InstallmentNumber` | `*int` | Número desta parcela dentro de um parcelamento (por exemplo, 2 de 6). |
| `InvoiceURL` | `string` | Link público da fatura hospedada no Asaas para enviar ao cliente. |
| `InvoiceNumber` | `string` | Número sequencial da fatura gerado pelo Asaas. |
| `ExternalReference` | `string` | Código da cobrança ou do pedido no seu sistema interno. |
| `Deleted` | `bool` | Indica se a cobrança foi removida (exclusão lógica). |
| `Anticipated` | `bool` | Indica se o recebimento desta cobrança já foi antecipado. |
| `Anticipable` | `bool` | Indica se esta cobrança está elegível para antecipação. |
| `CreditDate` | `Date` | Data em que o valor líquido foi creditado no saldo disponível da conta. |
| `EstimatedCreditDate` | `Date` | Data prevista para o valor líquido cair no saldo disponível. |
| `TransactionReceiptURL` | `string` | Link para o comprovante de pagamento após a confirmação. |
| `NossoNumero` | `string` | Número de identificação do boleto no banco emissor. |
| `BankSlipURL` | `string` | Link direto para baixar ou imprimir o PDF do boleto bancário. |
| `Discount` | `*PaymentDiscount` | Configuração de desconto aplicado a esta cobrança. |
| `Fine` | `*PaymentFine` | Configuração de multa por atraso aplicada a esta cobrança. |
| `Interest` | `*PaymentInterest` | Configuração de juros mensais por atraso aplicada a esta cobrança. |
| `Split` | `[]PaymentSplit` | Lista de regras de divisão (split) configuradas nesta cobrança. |
| `PostalService` | `bool` | Indica se o boleto é enviado pelos Correios ao endereço do cliente. |
| `DaysAfterDueDateToRegistrationCancellation` | `*int` | Quantidade de dias após o vencimento para cancelar automaticamente o registro do boleto. |
| `Chargeback` | `*PaymentChargeback` | Detalhes da contestação no cartão, quando a cobrança sofreu chargeback. |
| `Escrow` | `*PaymentEscrow` | Detalhes da retenção em conta garantia, quando aplicável. |
| `Refunds` | `[]PaymentRefund` | Lista de estornos registrados nesta cobrança. |
| `ThreeDSecureChallengeURL` | `string` | URL de autenticação 3D Secure que o cliente precisa concluir no banco emissor do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, use um cliente Sandbox.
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
res, _, err := client.Sandbox.FailRefund(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Sandbox.ForceOverdue

Força uma cobrança pendente no Sandbox a ficar vencida (OVERDUE) imediatamente para testar fluxos de atraso e cobrança.

**Quando usar:** Em testes no Sandbox, para testar alertas, juros, multa e webhooks de cobrança vencida.

**Rota da API:** `POST /v3/sandbox/payment/{id}/overdue`

```go
func (s *SandboxService) ForceOverdue(ctx context.Context, paymentID string) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `paymentID` | `string` | Sim | Código da cobrança no Sandbox. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança com status OVERDUE.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API (sempre "payment"). |
| `ID` | `string` | Código único da cobrança no Asaas (por exemplo, pay_080225913252). |
| `DateCreated` | `Date` | Data em que a cobrança foi criada (AAAA-MM-DD). |
| `Customer` | `string` | Código do cliente vinculado à cobrança. |
| `Subscription` | `string` | Código da assinatura que gerou esta cobrança, quando recorrente. |
| `Installment` | `string` | Código do parcelamento ao qual esta parcela pertence, quando parcelada. |
| `CheckoutSession` | `string` | Código da sessão de checkout que originou a cobrança, quando houver. |
| `PaymentLink` | `string` | Código do link de pagamento que gerou esta cobrança, quando houver. |
| `Value` | `Money` | Valor bruto da cobrança em reais. |
| `NetValue` | `*Money` | Valor líquido que entra na sua conta após descontar taxas do Asaas. |
| `OriginalValue` | `*Money` | Valor original antes de acréscimos de juros, multa ou alterações. |
| `InterestValue` | `*Money` | Valor de juros e multa somados por atraso no pagamento. |
| `Description` | `string` | Descrição da cobrança exibida na fatura do cliente. |
| `BillingType` | `BillingType` | Meio de pagamento da cobrança (boleto, cartão, Pix ou escolha do cliente). |
| `CreditCard` | `*CreditCardInfo` | Dados resumidos do cartão usado (últimos dígitos, bandeira e token), quando paga no cartão. |
| `CanBePaidAfterDueDate` | `bool` | Indica se a cobrança ainda aceita pagamento após a data de vencimento. |
| `PixTransaction` | `string` | Código da transação Pix vinculada ao pagamento, quando paga via Pix. |
| `PixQrCodeID` | `string` | Código do QR Code Pix estático que originou a cobrança, quando houver. |
| `Status` | `PaymentStatus` | Situação atual da cobrança (pendente, recebida, vencida, estornada, etc.). |
| `DueDate` | `Date` | Data de vencimento atual da cobrança (AAAA-MM-DD). |
| `OriginalDueDate` | `Date` | Data de vencimento original definida quando a cobrança foi criada. |
| `PaymentDate` | `Date` | Data em que o pagamento foi compensado no Asaas. |
| `ClientPaymentDate` | `Date` | Data em que o cliente final efetivamente realizou o pagamento. |
| `InstallmentNumber` | `*int` | Número desta parcela dentro de um parcelamento (por exemplo, 2 de 6). |
| `InvoiceURL` | `string` | Link público da fatura hospedada no Asaas para enviar ao cliente. |
| `InvoiceNumber` | `string` | Número sequencial da fatura gerado pelo Asaas. |
| `ExternalReference` | `string` | Código da cobrança ou do pedido no seu sistema interno. |
| `Deleted` | `bool` | Indica se a cobrança foi removida (exclusão lógica). |
| `Anticipated` | `bool` | Indica se o recebimento desta cobrança já foi antecipado. |
| `Anticipable` | `bool` | Indica se esta cobrança está elegível para antecipação. |
| `CreditDate` | `Date` | Data em que o valor líquido foi creditado no saldo disponível da conta. |
| `EstimatedCreditDate` | `Date` | Data prevista para o valor líquido cair no saldo disponível. |
| `TransactionReceiptURL` | `string` | Link para o comprovante de pagamento após a confirmação. |
| `NossoNumero` | `string` | Número de identificação do boleto no banco emissor. |
| `BankSlipURL` | `string` | Link direto para baixar ou imprimir o PDF do boleto bancário. |
| `Discount` | `*PaymentDiscount` | Configuração de desconto aplicado a esta cobrança. |
| `Fine` | `*PaymentFine` | Configuração de multa por atraso aplicada a esta cobrança. |
| `Interest` | `*PaymentInterest` | Configuração de juros mensais por atraso aplicada a esta cobrança. |
| `Split` | `[]PaymentSplit` | Lista de regras de divisão (split) configuradas nesta cobrança. |
| `PostalService` | `bool` | Indica se o boleto é enviado pelos Correios ao endereço do cliente. |
| `DaysAfterDueDateToRegistrationCancellation` | `*int` | Quantidade de dias após o vencimento para cancelar automaticamente o registro do boleto. |
| `Chargeback` | `*PaymentChargeback` | Detalhes da contestação no cartão, quando a cobrança sofreu chargeback. |
| `Escrow` | `*PaymentEscrow` | Detalhes da retenção em conta garantia, quando aplicável. |
| `Refunds` | `[]PaymentRefund` | Lista de estornos registrados nesta cobrança. |
| `ThreeDSecureChallengeURL` | `string` | URL de autenticação 3D Secure que o cliente precisa concluir no banco emissor do cartão. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, use um cliente Sandbox.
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
res, _, err := client.Sandbox.ForceOverdue(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Sandbox.SimulateChargeback

Abre uma contestação de cartão (chargeback) simulada em uma cobrança paga no Sandbox.

**Quando usar:** Em testes no Sandbox, para validar como seu sistema reage à abertura de um chargeback.

**Rota da API:** `POST /v3/sandbox/payment/{id}/chargeback`

```go
func (s *SandboxService) SimulateChargeback(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `paymentID` | `string` | Sim | Código da cobrança paga no Sandbox. |

**Retorno:** `(PaymentChargeback, *Response, error)`. Retorna o chargeback simulado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da contestação no Asaas. |
| `Payment` | `string` | Código da cobrança contestada. |
| `Installment` | `string` | Código do parcelamento contestado, quando a compra foi parcelada. |
| `CustomerAccount` | `string` | Código da conta do cliente associada à contestação. |
| `Status` | `ChargebackStatus` | Andamento atual da contestação (solicitada, em disputa, perdida, revertida ou encerrada). |
| `Reason` | `ChargebackReason` | Motivo informado pela operadora do cartão para a contestação. |
| `DisputeStartDate` | `Date` | Data em que a disputa da contestação foi iniciada. |
| `Value` | `*Money` | Valor contestado em reais. |
| `PaymentDate` | `Date` | Data original em que a compra foi paga. |
| `CreditCard` | `*ChargebackCreditCard` | Dados resumidos do cartão usado na transação contestada. |
| `DisputeStatus` | `ChargebackDisputeStatus` | Situação da defesa enviada na disputa (enviada, aceita ou recusada). |
| `DeadlineToSendDisputeDocuments` | `Date` | Data limite para enviar comprovantes e defender a contestação. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, use um cliente Sandbox. Se receber ErrBadRequest, confirme se a cobrança está paga no cartão.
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
res, _, err := client.Sandbox.SimulateChargeback(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Sandbox.SimulateChargebackDispute

Avança um chargeback simulado no Sandbox para a fase de disputa.

**Quando usar:** Em testes no Sandbox, para avançar um chargeback simulado para a etapa de disputa.

**Rota da API:** `POST /v3/sandbox/payment/{id}/chargeback/dispute`

```go
func (s *SandboxService) SimulateChargebackDispute(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `paymentID` | `string` | Sim | Código da cobrança no Sandbox. |

**Retorno:** `(PaymentChargeback, *Response, error)`. Retorna o chargeback atualizado em disputa.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da contestação no Asaas. |
| `Payment` | `string` | Código da cobrança contestada. |
| `Installment` | `string` | Código do parcelamento contestado, quando a compra foi parcelada. |
| `CustomerAccount` | `string` | Código da conta do cliente associada à contestação. |
| `Status` | `ChargebackStatus` | Andamento atual da contestação (solicitada, em disputa, perdida, revertida ou encerrada). |
| `Reason` | `ChargebackReason` | Motivo informado pela operadora do cartão para a contestação. |
| `DisputeStartDate` | `Date` | Data em que a disputa da contestação foi iniciada. |
| `Value` | `*Money` | Valor contestado em reais. |
| `PaymentDate` | `Date` | Data original em que a compra foi paga. |
| `CreditCard` | `*ChargebackCreditCard` | Dados resumidos do cartão usado na transação contestada. |
| `DisputeStatus` | `ChargebackDisputeStatus` | Situação da defesa enviada na disputa (enviada, aceita ou recusada). |
| `DeadlineToSendDisputeDocuments` | `Date` | Data limite para enviar comprovantes e defender a contestação. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, use um cliente Sandbox.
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
res, _, err := client.Sandbox.SimulateChargebackDispute(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Sandbox.SimulateChargebackDisputeLose

Simula perda na disputa de um chargeback no Sandbox.

**Quando usar:** Em testes no Sandbox, para testar o fluxo financeiro quando você perde a disputa.

**Rota da API:** `POST /v3/sandbox/payment/{id}/chargeback/dispute/lose`

```go
func (s *SandboxService) SimulateChargebackDisputeLose(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `paymentID` | `string` | Sim | Código da cobrança no Sandbox. |

**Retorno:** `(PaymentChargeback, *Response, error)`. Retorna o chargeback marcado como perdido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da contestação no Asaas. |
| `Payment` | `string` | Código da cobrança contestada. |
| `Installment` | `string` | Código do parcelamento contestado, quando a compra foi parcelada. |
| `CustomerAccount` | `string` | Código da conta do cliente associada à contestação. |
| `Status` | `ChargebackStatus` | Andamento atual da contestação (solicitada, em disputa, perdida, revertida ou encerrada). |
| `Reason` | `ChargebackReason` | Motivo informado pela operadora do cartão para a contestação. |
| `DisputeStartDate` | `Date` | Data em que a disputa da contestação foi iniciada. |
| `Value` | `*Money` | Valor contestado em reais. |
| `PaymentDate` | `Date` | Data original em que a compra foi paga. |
| `CreditCard` | `*ChargebackCreditCard` | Dados resumidos do cartão usado na transação contestada. |
| `DisputeStatus` | `ChargebackDisputeStatus` | Situação da defesa enviada na disputa (enviada, aceita ou recusada). |
| `DeadlineToSendDisputeDocuments` | `Date` | Data limite para enviar comprovantes e defender a contestação. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, use um cliente Sandbox.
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
res, _, err := client.Sandbox.SimulateChargebackDisputeLose(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Sandbox.SimulateChargebackDisputeWin

Simula vitória na disputa de um chargeback no Sandbox.

**Quando usar:** Em testes no Sandbox, para testar o fluxo de reversão quando você ganha a disputa.

**Rota da API:** `POST /v3/sandbox/payment/{id}/chargeback/dispute/win`

```go
func (s *SandboxService) SimulateChargebackDisputeWin(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `paymentID` | `string` | Sim | Código da cobrança no Sandbox. |

**Retorno:** `(PaymentChargeback, *Response, error)`. Retorna o chargeback revertido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único da contestação no Asaas. |
| `Payment` | `string` | Código da cobrança contestada. |
| `Installment` | `string` | Código do parcelamento contestado, quando a compra foi parcelada. |
| `CustomerAccount` | `string` | Código da conta do cliente associada à contestação. |
| `Status` | `ChargebackStatus` | Andamento atual da contestação (solicitada, em disputa, perdida, revertida ou encerrada). |
| `Reason` | `ChargebackReason` | Motivo informado pela operadora do cartão para a contestação. |
| `DisputeStartDate` | `Date` | Data em que a disputa da contestação foi iniciada. |
| `Value` | `*Money` | Valor contestado em reais. |
| `PaymentDate` | `Date` | Data original em que a compra foi paga. |
| `CreditCard` | `*ChargebackCreditCard` | Dados resumidos do cartão usado na transação contestada. |
| `DisputeStatus` | `ChargebackDisputeStatus` | Situação da defesa enviada na disputa (enviada, aceita ou recusada). |
| `DeadlineToSendDisputeDocuments` | `Date` | Data limite para enviar comprovantes e defender a contestação. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, use um cliente Sandbox.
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
res, _, err := client.Sandbox.SimulateChargebackDisputeWin(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Sandbox.UpdateAccountOpeningPermissionStatus

Simula mudança de status do BC Protege+ no ambiente Sandbox.

**Quando usar:** Em testes de homologação, para simular mudança de retorno do BC Protege+.

**Rota da API:** `POST /v3/sandbox/myAccount/accountOpeningPermission/updateStatus`

```go
func (s *SandboxService) UpdateAccountOpeningPermissionStatus(ctx context.Context, in SandboxUpdateAccountOpeningPermissionRequest) (AccountOpeningPermission, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Status` | `string` | Sim | Situação atual do registro no seu ciclo de vida. |

**Retorno:** `(AccountOpeningPermission, *Response, error)`. Retorna o status simulado atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `string` | Situação atual do registro no seu ciclo de vida. |
| `BlockedPersons` | `[]AccountOpeningPermissionBlockedPerson` | Lista de pessoas ou empresas com bloqueio ativo no BC Protege+. |

**Erros para tratar:**

- `APIError`: Se receber ErrSandboxOnly, use um cliente configurado para Sandbox.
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
perm, _, err := client.Sandbox.UpdateAccountOpeningPermissionStatus(ctx, asaas.SandboxUpdateAccountOpeningPermissionRequest{
	Status: "APPROVED",
})
if err != nil {
	return err
}
fmt.Println(perm.Status)
```

