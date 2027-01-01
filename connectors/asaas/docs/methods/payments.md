# Payments (Asaas SDK para Go)

Criação, consulta, alteração, estorno, captura, recebimento em dinheiro, documentos, divisões (splits) e simulação de cobranças no Asaas.

### Payments.All

Percorre automaticamente todas as páginas de cobranças que atendem aos filtros, entregando uma cobrança por vez.

**Quando usar:** Para conciliar ou exportar todas as cobranças de um período sem gerenciar páginas manualmente.

**Rota da API:** `GET /v3/payments`

```go
func (s *PaymentsService) All(ctx context.Context, opts PaymentListOptions) iter.Seq2[Payment, error]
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

**Retorno:** `iter.Seq2[Payment, error]`. Retorna um iterador Go (iter.Seq2) sobre todas as cobranças encontradas.

**Erros para tratar:**

- `APIError`: Se receber ErrNoProgress ou ErrTooManyPages, interrompa a leitura e ajuste os filtros ou MaxPages. Em erro HTTP, confira conexão e chave da API.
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
for item, err := range client.Payments.All(ctx, asaas.PaymentListOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Payments.AllPaidSplits

Percorre automaticamente todas as páginas de splits pagos pela conta.

**Quando usar:** Para conciliar todos os repasses pagos pela conta em um período.

**Rota da API:** `GET /v3/payments/splits/paid`

```go
func (s *PaymentsService) AllPaidSplits(ctx context.Context, opts SplitListOptions) iter.Seq2[PaymentSplitRecord, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.PaymentID` | `string` | Não | Filtra splits de uma cobrança específica. |
| `opts.Status` | `SplitStatus` | Não | Filtra pela situação do split. |
| `opts.PaymentConfirmedDateFrom` | `Date` | Não | Data inicial de confirmação da cobrança. |
| `opts.PaymentConfirmedDateTo` | `Date` | Não | Data final de confirmação da cobrança. |
| `opts.CreditDateFrom` | `Date` | Não | Data inicial de crédito do split. |
| `opts.CreditDateTo` | `Date` | Não | Data final de crédito do split. |

**Retorno:** `iter.Seq2[PaymentSplitRecord, error]`. Retorna um iterador Go (iter.Seq2) sobre todos os splits pagos encontrados.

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
for item, err := range client.Payments.AllPaidSplits(ctx, asaas.SplitListOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Payments.AllReceivedSplits

Percorre automaticamente todas as páginas de splits recebidos pela conta.

**Quando usar:** Para conciliar todos os repasses recebidos pela conta automaticamente.

**Rota da API:** `GET /v3/payments/splits/received`

```go
func (s *PaymentsService) AllReceivedSplits(ctx context.Context, opts SplitListOptions) iter.Seq2[PaymentSplitRecord, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.PaymentID` | `string` | Não | Filtra splits de uma cobrança específica. |
| `opts.Status` | `SplitStatus` | Não | Filtra pela situação do split. |
| `opts.PaymentConfirmedDateFrom` | `Date` | Não | Data inicial de confirmação da cobrança. |
| `opts.PaymentConfirmedDateTo` | `Date` | Não | Data final de confirmação da cobrança. |
| `opts.CreditDateFrom` | `Date` | Não | Data inicial de crédito do split. |
| `opts.CreditDateTo` | `Date` | Não | Data final de crédito do split. |

**Retorno:** `iter.Seq2[PaymentSplitRecord, error]`. Retorna um iterador Go (iter.Seq2) sobre todos os splits recebidos encontrados.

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
for item, err := range client.Payments.AllReceivedSplits(ctx, asaas.SplitListOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Payments.BillingInfo

Retorna os dados consolidados de pagamento de uma cobrança (Pix, cartão e boleto, conforme aplicável).

**Quando usar:** Para recuperar em uma só chamada os dados consolidados de Pix, boleto e cartão da cobrança.

**Rota da API:** `GET /v3/payments/{id}/billingInfo`

```go
func (s *PaymentsService) BillingInfo(ctx context.Context, id string) (PaymentBillingInfo, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |

**Retorno:** `(PaymentBillingInfo, *Response, error)`. Retorna as informações de cobrança agrupadas por Pix, cartão de crédito e boleto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pix` | `*PaymentPixQRCode` | Dados do QR Code Pix da cobrança, quando disponíveis. |
| `CreditCard` | `*CreditCardInfo` | Dados resumidos do cartão usado, quando paga no cartão. |
| `BankSlip` | `*BankSlipBillingInfo` | Dados do boleto bancário, quando disponíveis. |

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
res, _, err := client.Payments.BillingInfo(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.CaptureAuthorized

Captura (efetiva) uma cobrança de cartão de crédito que estava apenas pré-autorizada. Atenção: efetiva a movimentação de dinheiro no cartão do cliente e não pode ser desfeita sem estorno. Nunca é repetida automaticamente.

**Quando usar:** Para efetivar uma venda no cartão que foi criada com AuthorizeOnly e estava aguardando confirmação.

**Rota da API:** `POST /v3/payments/{id}/captureAuthorizedPayment`

```go
func (s *PaymentsService) CaptureAuthorized(ctx context.Context, id string) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança pré-autorizada a capturar. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança atualizada após a captura.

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

- `APIError`: Se receber ErrNotFound, confira o código. Se receber ErrBadRequest, verifique com Status se a cobrança ainda está pré-autorizada e dentro do prazo.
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
res, _, err := client.Payments.CaptureAuthorized(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.Create

Cria uma nova cobrança (Pix, boleto, cartão via link ou indefinida). Atenção: se o cliente estiver com notificações ligadas, o Asaas avisa o cliente final automaticamente com a fatura. O SDK nunca repete esta chamada sozinho em erro de rede para evitar cobrança duplicada.

**Quando usar:** Para emitir uma nova cobrança via Pix, boleto ou fatura hospedada para um cliente cadastrado.

**Rota da API:** `POST /v3/payments`

```go
func (s *PaymentsService) Create(ctx context.Context, in PaymentCreate) (Payment, *Response, error)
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

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança criada com código, status inicial e links de pagamento.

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

- `APIError`: Se receber ErrBadRequest, corrija valor, vencimento, cliente ou regras de split conforme a mensagem. Em erro de rede ou 5xx, consulte as cobranças do cliente antes de tentar novamente para não cobrar duas vezes.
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
cob, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
	Customer:    "cus_000005401844",
	BillingType: asaas.BillingTypePix,
	Value:       valor,
	DueDate:     venc,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.InvoiceURL)
```

### Payments.CreateWithCreditCard

Cria e processa imediatamente uma cobrança no cartão de crédito (ou pré-autoriza, quando AuthorizeOnly for true). Atenção: movimenta dinheiro no cartão do cliente, pode avisar o cliente final e não pode ser desfeita automaticamente (estorno exige chamada própria). Nunca é repetida automaticamente pelo SDK.

**Quando usar:** Para criar e cobrar imediatamente no cartão de crédito (ou apenas pré-autorizar o valor).

**Rota da API:** `POST /v3/payments/`

```go
func (s *PaymentsService) CreateWithCreditCard(ctx context.Context, in PaymentCreateWithCreditCard) (Payment, *Response, error)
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

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança com o status resultante da autorização ou confirmação no cartão.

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

- `APIError`: Se receber ErrBadRequest, verifique os dados do cartão ou o motivo da recusa da operadora. Em erro de rede ou 5xx, consulte as cobranças do cliente antes de tentar de novo para evitar cobrança dupla.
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
cob, _, err := client.Payments.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{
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

### Payments.Delete

Remove uma cobrança (exclusão lógica). Cobranças removidas deixam de poder ser pagas e podem ser recuperadas depois com Restore. Nunca é repetida automaticamente.

**Quando usar:** Para cancelar uma cobrança em aberto que não deve mais ser paga pelo cliente.

**Rota da API:** `DELETE /v3/payments/{id}`

```go
func (s *PaymentsService) Delete(ctx context.Context, id string) (PaymentDeleteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança a remover (por exemplo, pay_080225913252). |

**Retorno:** `(PaymentDeleteResult, *Response, error)`. Retorna confirmação com o código da cobrança e Deleted igual a true.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código da cobrança removida. |
| `Deleted` | `bool` | Confirma que a cobrança foi removida (true). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira se a cobrança existe. Se receber ErrBadRequest, verifique o status atual com Get (cobranças já pagas não podem ser removidas; use Refund).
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
res, _, err := client.Payments.Delete(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.DeleteDocument

Remove um documento anexado a uma cobrança. A remoção do anexo não pode ser desfeita (será preciso enviar o arquivo novamente). Nunca é repetida automaticamente.

**Quando usar:** Para excluir um documento anexado por engano a uma cobrança.

**Rota da API:** `DELETE /v3/payments/{id}/documents/{documentId}`

```go
func (s *PaymentsService) DeleteDocument(ctx context.Context, id, documentID string) (PaymentDocumentDeleteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |
| `documentID` | `string` | Sim | Código do documento a remover. |

**Retorno:** `(PaymentDocumentDeleteResult, *Response, error)`. Retorna confirmação da remoção do documento.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código do documento removido. |
| `Deleted` | `bool` | Confirma que o documento foi removido (true). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira se o documento já foi removido usando ListDocuments.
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
res, _, err := client.Payments.DeleteDocument(ctx, "pay_080225913252", "doc_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.Get

Busca os dados completos de uma cobrança pelo código dela no Asaas, incluindo valores, vencimento, status, links de fatura e boleto.

**Quando usar:** Quando já tiver o código da cobrança e precisar de todos os detalhes, links de fatura, splits ou estornos.

**Rota da API:** `GET /v3/payments/{id}`

```go
func (s *PaymentsService) Get(ctx context.Context, id string) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único da cobrança no Asaas (por exemplo, pay_080225913252). |

**Retorno:** `(Payment, *Response, error)`. Retorna todos os dados da cobrança encontrada e os metadados da resposta HTTP.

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

- `APIError`: Se receber ErrNotFound, confira o código da cobrança e se está na conta certa (produção ou sandbox). Se receber ErrUnauthorized, verifique a chave da API.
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
res, _, err := client.Payments.Get(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.GetDocument

Busca os dados de um documento específico anexado a uma cobrança.

**Quando usar:** Para obter os links de visualização e download de um anexo específico da cobrança.

**Rota da API:** `GET /v3/payments/{id}/documents/{documentId}`

```go
func (s *PaymentsService) GetDocument(ctx context.Context, id, documentID string) (PaymentDocument, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |
| `documentID` | `string` | Sim | Código do documento anexado. |

**Retorno:** `(PaymentDocument, *Response, error)`. Retorna os metadados e links do documento encontrado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("paymentDocument"). |
| `ID` | `string` | Código único do documento anexado. |
| `Name` | `string` | Nome exibido para o documento. |
| `Type` | `PaymentDocumentType` | Categoria do documento (nota fiscal, contrato, mídia, documento ou outro). |
| `AvailableAfterPayment` | `bool` | Quando true, o cliente só acessa o arquivo depois de pagar a cobrança. |
| `File` | `*PaymentDocumentFile` | Metadados e links do arquivo enviado. |
| `Deleted` | `bool` | Indica se o documento foi removido. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, liste os anexos com ListDocuments para conferir o código correto.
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
res, _, err := client.Payments.GetDocument(ctx, "pay_080225913252", "doc_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.GetPaidSplit

Busca os detalhes de um repasse (split) pago específico pelo código dele.

**Quando usar:** Para inspecionar status, valor e cobrança de origem de um repasse pago específico.

**Rota da API:** `GET /v3/payments/splits/paid/{id}`

```go
func (s *PaymentsService) GetPaidSplit(ctx context.Context, id string) (PaymentSplitRecord, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único do split pago. |

**Retorno:** `(PaymentSplitRecord, *Response, error)`. Retorna os dados do split pago.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro de split. |
| `WalletID` | `string` | Código da carteira Asaas de destino. |
| `OriginAccountID` | `string` | Código da conta de origem que pagou o split. |
| `DestinationAccountID` | `string` | Código da conta de destino que recebeu o split. |
| `FixedValue` | `*Money` | Valor fixo configurado para o repasse em reais. |
| `PercentualValue` | `*Decimal` | Percentual configurado para o repasse. |
| `TotalValue` | `*Money` | Valor total efetivo do repasse em reais. |
| `CancellationReason` | `SplitCancellationReason` | Motivo do cancelamento do repasse, quando houver. |
| `Status` | `SplitStatus` | Situação atual do repasse. |
| `ExternalReference` | `string` | Referência externa do repasse no seu sistema. |
| `Description` | `string` | Descrição do repasse. |
| `CreditDate` | `Date` | Data de crédito do repasse na conta destino. |
| `Payment` | `*SplitPaymentInfo` | Resumo da cobrança que originou este repasse. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código do split na listagem de splits pagos.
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
res, _, err := client.Payments.GetPaidSplit(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.GetReceivedSplit

Busca os detalhes de um repasse (split) recebido específico pelo código dele.

**Quando usar:** Para inspecionar detalhes e data de crédito de um repasse recebido específico.

**Rota da API:** `GET /v3/payments/splits/received/{id}`

```go
func (s *PaymentsService) GetReceivedSplit(ctx context.Context, id string) (PaymentSplitRecord, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único do split recebido. |

**Retorno:** `(PaymentSplitRecord, *Response, error)`. Retorna os dados do split recebido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro de split. |
| `WalletID` | `string` | Código da carteira Asaas de destino. |
| `OriginAccountID` | `string` | Código da conta de origem que pagou o split. |
| `DestinationAccountID` | `string` | Código da conta de destino que recebeu o split. |
| `FixedValue` | `*Money` | Valor fixo configurado para o repasse em reais. |
| `PercentualValue` | `*Decimal` | Percentual configurado para o repasse. |
| `TotalValue` | `*Money` | Valor total efetivo do repasse em reais. |
| `CancellationReason` | `SplitCancellationReason` | Motivo do cancelamento do repasse, quando houver. |
| `Status` | `SplitStatus` | Situação atual do repasse. |
| `ExternalReference` | `string` | Referência externa do repasse no seu sistema. |
| `Description` | `string` | Descrição do repasse. |
| `CreditDate` | `Date` | Data de crédito do repasse na conta destino. |
| `Payment` | `*SplitPaymentInfo` | Resumo da cobrança que originou este repasse. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código do split na listagem de splits recebidos.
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
res, _, err := client.Payments.GetReceivedSplit(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.IdentificationField

Retorna a linha digitável, o código de barras e o nosso número do boleto bancário de uma cobrança.

**Quando usar:** Para obter linha digitável e código de barras e exibir o boleto na sua aplicação.

**Rota da API:** `GET /v3/payments/{id}/identificationField`

```go
func (s *PaymentsService) IdentificationField(ctx context.Context, id string) (PaymentIdentificationField, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança de boleto no Asaas. |

**Retorno:** `(PaymentIdentificationField, *Response, error)`. Retorna linha digitável, nosso número e código de barras do boleto.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `IdentificationField` | `string` | Linha digitável do boleto para copiar e pagar no banco. |
| `NossoNumero` | `string` | Número de controle do boleto no banco. |
| `BarCode` | `string` | Sequência numérica usada para desenhar o código de barras do boleto. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da cobrança. Se receber ErrBadRequest, confirme com Get se o meio de pagamento gera boleto.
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
res, _, err := client.Payments.IdentificationField(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.Limits

Consulta os limites diários de criação de cobranças da conta e quanto já foi usado no dia.

**Quando usar:** Para verificar quantas cobranças ainda podem ser criadas no dia antes de um lote grande.

**Rota da API:** `GET /v3/payments/limits`

```go
func (s *PaymentsService) Limits(ctx context.Context) (PaymentLimits, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |

**Retorno:** `(PaymentLimits, *Response, error)`. Retorna o limite diário, a quantidade usada hoje e se o limite já foi atingido.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Creation` | `PaymentCreationLimits` | Limites aplicáveis à criação de novas cobranças. |

**Erros para tratar:**

- `APIError`: Se receber ErrUnauthorized, verifique se a chave da API está ativa e corresponde ao ambiente configurado.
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
res, _, err := client.Payments.Limits(ctx)
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.List

Lista cobranças em páginas com filtros por cliente, status, forma de pagamento, vencimento, data de pagamento, assinatura, parcelamento ou referência externa.

**Quando usar:** Para consultar cobranças paginadas filtrando por cliente, vencimento, status, pagamento ou meio escolhido.

**Rota da API:** `GET /v3/payments`

```go
func (s *PaymentsService) List(ctx context.Context, opts PaymentListOptions) (Page[Payment], *Response, error)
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

**Retorno:** `(Page[Payment], *Response, error)`. Retorna uma página com as cobranças encontradas, total de registros e indicador de próximas páginas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira o formato das datas (AAAA-MM-DD) e os filtros enviados. Em ErrRateLimited, aguarde o prazo em RetryAfter antes de tentar novamente.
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
page, _, err := client.Payments.List(ctx, asaas.PaymentListOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Payments.ListContractualEffectRestrictions

Lista restrições contratuais de registro de recebíveis (como travas bancárias) que impedem a antecipação de uma cobrança.

**Quando usar:** Para descobrir se existe trava bancária ou registro de recebíveis bloqueando a antecipação da cobrança.

**Rota da API:** `GET /v3/payments/{id}/contractualEffectRestrictions`

```go
func (s *PaymentsService) ListContractualEffectRestrictions(ctx context.Context, id string, opts ListOptions) (Page[ContractualEffectRestriction], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |

**Retorno:** `(Page[ContractualEffectRestriction], *Response, error)`. Retorna uma página com as restrições contratuais encontradas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da cobrança.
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
page, _, err := client.Payments.ListContractualEffectRestrictions(ctx, "pay_080225913252", asaas.ListOptions{Limit: 20})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Payments.ListDocuments

Lista os documentos anexados a uma cobrança (como nota fiscal, contrato ou comprovante).

**Quando usar:** Para listar notas, contratos ou recibos anexados a uma cobrança.

**Rota da API:** `GET /v3/payments/{id}/documents`

```go
func (s *PaymentsService) ListDocuments(ctx context.Context, id string) (Page[PaymentDocument], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |

**Retorno:** `(Page[PaymentDocument], *Response, error)`. Retorna a página com os documentos anexados à cobrança.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da cobrança.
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
page, _, err := client.Payments.ListDocuments(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Payments.ListPaidSplits

Lista em páginas os repasses (splits) pagos pela sua conta para outras carteiras Asaas.

**Quando usar:** Para consultar em páginas os repasses pagos pela sua conta a carteiras parceiras.

**Rota da API:** `GET /v3/payments/splits/paid`

```go
func (s *PaymentsService) ListPaidSplits(ctx context.Context, opts SplitListOptions) (Page[PaymentSplitRecord], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.PaymentID` | `string` | Não | Filtra splits de uma cobrança específica. |
| `opts.Status` | `SplitStatus` | Não | Filtra pela situação do split. |
| `opts.PaymentConfirmedDateFrom` | `Date` | Não | Data inicial de confirmação da cobrança. |
| `opts.PaymentConfirmedDateTo` | `Date` | Não | Data final de confirmação da cobrança. |
| `opts.CreditDateFrom` | `Date` | Não | Data inicial de crédito do split. |
| `opts.CreditDateTo` | `Date` | Não | Data final de crédito do split. |

**Retorno:** `(Page[PaymentSplitRecord], *Response, error)`. Retorna uma página de registros de splits pagos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise o formato das datas e os filtros de status enviados.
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
page, _, err := client.Payments.ListPaidSplits(ctx, asaas.SplitListOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Payments.ListReceivedSplits

Lista em páginas os repasses (splits) recebidos pela sua conta a partir de cobranças de terceiros.

**Quando usar:** Para consultar em páginas os repasses recebidos pela sua conta de vendas de terceiros.

**Rota da API:** `GET /v3/payments/splits/received`

```go
func (s *PaymentsService) ListReceivedSplits(ctx context.Context, opts SplitListOptions) (Page[PaymentSplitRecord], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.PaymentID` | `string` | Não | Filtra splits de uma cobrança específica. |
| `opts.Status` | `SplitStatus` | Não | Filtra pela situação do split. |
| `opts.PaymentConfirmedDateFrom` | `Date` | Não | Data inicial de confirmação da cobrança. |
| `opts.PaymentConfirmedDateTo` | `Date` | Não | Data final de confirmação da cobrança. |
| `opts.CreditDateFrom` | `Date` | Não | Data inicial de crédito do split. |
| `opts.CreditDateTo` | `Date` | Não | Data final de crédito do split. |

**Retorno:** `(Page[PaymentSplitRecord], *Response, error)`. Retorna uma página de registros de splits recebidos.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise o formato das datas e os filtros enviados.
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
page, _, err := client.Payments.ListReceivedSplits(ctx, asaas.SplitListOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Payments.ListRefunds

Lista todos os estornos já realizados ou em andamento em uma cobrança.

**Quando usar:** Para conferir o histórico de estornos totais ou parciais já feitos em uma cobrança.

**Rota da API:** `GET /v3/payments/{id}/refunds`

```go
func (s *PaymentsService) ListRefunds(ctx context.Context, id string) (Page[PaymentRefund], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |

**Retorno:** `(Page[PaymentRefund], *Response, error)`. Retorna a página com os registros de estorno da cobrança.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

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
page, _, err := client.Payments.ListRefunds(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Payments.PayWithCard

Paga uma cobrança já existente usando cartão de crédito ou voucher. Atenção: movimenta dinheiro no cartão do cliente e não pode ser desfeita automaticamente. Nunca é repetida automaticamente.

**Quando usar:** Para quitar uma cobrança já criada usando cartão de crédito ou cartão voucher.

**Rota da API:** `POST /v3/payments/{id}/payWithCard`

```go
func (s *PaymentsService) PayWithCard(ctx context.Context, id string, in PaymentPayWithCard) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança a pagar. |
| `in.CardType` | `CardTransactionType` | Sim | Tipo de cartão usado na transação (obrigatório). |
| `in.Card.HolderName` | `string` | Sim | Nome do titular exatamente como impresso no cartão. |
| `in.Card.Number` | `string` | Sim | Número completo do cartão (PAN) ou número oficial da nota fiscal. |
| `in.Card.ExpiryMonth` | `string` | Sim | Mês de validade do cartão com dois dígitos ("01" a "12"). |
| `in.Card.ExpiryYear` | `string` | Sim | Ano de validade do cartão com quatro dígitos (por exemplo, "2029"). |
| `in.Card.CCV` | `string` | Sim | Código de segurança do cartão (3 ou 4 dígitos no verso). |
| `in.Card.Holder.Name` | `string` | Sim | Nome identificador do item, produto, link, webhook ou titular. |
| `in.Card.Holder.Email` | `string` | Sim | Endereço de e-mail principal. |
| `in.Card.Holder.CPFCNPJ` | `string` | Sim | CPF ou CNPJ, só com números. |
| `in.Card.Holder.PostalCode` | `string` | Sim | CEP do endereço, só com números. |
| `in.Card.Holder.Address` | `*string` | Não | Nome da rua, avenida ou logradouro do endereço. |
| `in.Card.Holder.AddressNumber` | `*string` | Não | Número do imóvel no endereço. |
| `in.Card.Holder.Complement` | `*string` | Não | Informação adicional do endereço, como apartamento, sala, conjunto ou bloco. |
| `in.Card.Holder.Province` | `*string` | Não | Bairro ou distrito do endereço. |
| `in.Card.Holder.City` | `*string` | Não | Código numérico interno da cidade no Asaas (ou objeto completo da cidade). |
| `in.Card.Holder.UF` | `*string` | Não | Sigla do estado brasileiro com duas letras (por exemplo, SP). |
| `in.Card.Holder.Country` | `*string` | Não | Nome do país do endereço. |
| `in.Card.Holder.Phone` | `*string` | Não | Telefone fixo com DDD, só com números. |
| `in.Card.Holder.MobilePhone` | `*string` | Não | Telefone celular com DDD, só com números. |
| `in.CardToken` | `*string` | Não | Token de cartão salvo anteriormente. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança atualizada após o processamento.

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

- `APIError`: Se receber ErrBadRequest, revise o tipo de transação e os dados do cartão. Em erro de rede ou 5xx, consulte Status antes de tentar novamente.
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
token := "tok_card_exemplo"
cob, _, err := client.Payments.PayWithCard(ctx, "pay_080225913252", asaas.PaymentPayWithCard{
	CardType:  asaas.CardTransactionTypeCredit,
	CardToken: &token,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.Status)
```

### Payments.PayWithCreditCard

Paga uma cobrança já existente usando cartão de crédito (dados do cartão ou token). Atenção: movimenta dinheiro no cartão do cliente, pode avisar o cliente final e não pode ser desfeita automaticamente. Nunca é repetida automaticamente.

**Quando usar:** Para processar pagamento com cartão de crédito em uma cobrança já criada anteriormente.

**Rota da API:** `POST /v3/payments/{id}/payWithCreditCard`

```go
func (s *PaymentsService) PayWithCreditCard(ctx context.Context, id string, in PaymentPayWithCreditCard) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança a pagar. |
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
| `in.CreditCardToken` | `*string` | Não | Token de um cartão já cadastrado anteriormente. |
| `in.ThreeDSecure.CallbackURL` | `string` | Sim | URL para onde o comprador volta após concluir o desafio 3D Secure (3DS2). |
| `in.DeviceInfo.ColorDepth` | `int` | Sim | Profundidade de cor da tela do comprador em bits (por exemplo, 24). |
| `in.DeviceInfo.ScreenHeight` | `int` | Sim | Altura da tela do navegador do comprador em pixels. |
| `in.DeviceInfo.ScreenWidth` | `int` | Sim | Largura da tela do navegador do comprador em pixels. |
| `in.DeviceInfo.TimeZoneOffset` | `int` | Sim | Diferença de fuso horário do navegador do comprador em horas. |
| `in.DeviceInfo.Language` | `string` | Sim | Idioma do navegador do comprador (por exemplo, "pt-BR"). |
| `in.DeviceInfo.UserAgent` | `string` | Sim | Texto User-Agent do navegador do comprador para análise 3D Secure. |
| `in.DeviceInfo.RemoteIP` | `string` | Sim | Endereço IP do comprador no momento da transação, exigido pelo antifraude. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança atualizada após o processamento no cartão.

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

- `APIError`: Se receber ErrBadRequest, revise os dados do cartão ou oriente o cliente a tentar outro cartão. Em erro de rede ou 5xx, consulte Status antes de tentar novamente.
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
token := "tok_card_exemplo"
cob, _, err := client.Payments.PayWithCreditCard(ctx, "pay_080225913252", asaas.PaymentPayWithCreditCard{
	CreditCardToken: &token,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.Status)
```

### Payments.PixQRCode

Retorna a imagem do QR Code Pix em base64, o código Pix Copia e Cola e a data de validade para uma cobrança.

**Quando usar:** Para obter a imagem base64 e o código Pix Copia e Cola e exibir na tela de pagamento.

**Rota da API:** `GET /v3/payments/{id}/pixQrCode`

```go
func (s *PaymentsService) PixQRCode(ctx context.Context, id string) (PaymentPixQRCode, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |

**Retorno:** `(PaymentPixQRCode, *Response, error)`. Retorna a imagem em base64, o código copia e cola (payload) e a validade do QR Code Pix.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `EncodedImage` | `string` | Imagem PNG do QR Code codificada em base64. |
| `Payload` | `string` | Código Pix Copia e Cola para o cliente colar no aplicativo do banco. |
| `ExpirationDate` | `string` | Data e hora em que o QR Code Pix expira. |
| `Description` | `string` | Descrição exibida ao pagador no aplicativo bancário. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da cobrança. Se receber ErrBadRequest, confirme com Get se a cobrança aceita Pix e ainda está em aberto.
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
res, _, err := client.Payments.PixQRCode(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.ReceiveInCash

Marca uma cobrança em aberto como recebida em dinheiro (ou por fora do Asaas), baixando a pendência sem movimentar saldo na conta Asaas. Atenção: se NotifyCustomer for true, o Asaas envia confirmação de pagamento ao cliente final. Nunca é repetida automaticamente.

**Quando usar:** Quando o cliente pagou em dinheiro ou fora do Asaas e você quer dar baixa na cobrança.

**Rota da API:** `POST /v3/payments/{id}/receiveInCash`

```go
func (s *PaymentsService) ReceiveInCash(ctx context.Context, id string, in PaymentReceiveInCash) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança recebida fora do Asaas. |
| `in.PaymentDate` | `*Date` | Não | Data em que o cliente efetuou o pagamento (AAAA-MM-DD). |
| `in.Value` | `*Money` | Não | Valor recebido em reais. |
| `in.NotifyCustomer` | `*bool` | Não | Quando true, envia aviso ao cliente confirmando que a cobrança foi quitada. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança atualizada com status de recebida em dinheiro.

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

- `APIError`: Se receber ErrNotFound, confira o código. Se receber ErrBadRequest, verifique com Get se a cobrança já foi paga ou removida.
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
cob, _, err := client.Payments.ReceiveInCash(ctx, "pay_080225913252", asaas.PaymentReceiveInCash{
	PaymentDate:    &dataPag,
	Value:          &valor,
	NotifyCustomer: &avisar,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.Status)
```

### Payments.Refund

Estorna total ou parcialmente uma cobrança já recebida ou confirmada. Atenção: movimenta dinheiro devolvendo o valor ao pagador, pode avisar o cliente final e não pode ser desfeito depois de processado. Nunca é repetida automaticamente.

**Quando usar:** Para devolver integral ou parcialmente uma cobrança já paga via Pix ou cartão.

**Rota da API:** `POST /v3/payments/{id}/refund`

```go
func (s *PaymentsService) Refund(ctx context.Context, id string, in PaymentRefundRequest) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança que será estornada. |
| `in.Value` | `*Money` | Não | Valor parcial a estornar em reais. Deixe vazio para estornar o valor total. |
| `in.Description` | `*string` | Não | Motivo do estorno para registro histórico. |
| `in.SplitRefunds.ID` | `string` | Sim | Código do split a reverter (obrigatório). |
| `in.SplitRefunds.Value` | `Money` | Sim | Valor em reais a estornar desse split (obrigatório). |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança atualizada com os dados do estorno.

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

- `APIError`: Se receber ErrBadRequest, confira o saldo disponível na conta e se o valor não ultrapassa o valor pago. Em erro de rede ou 5xx, consulte ListRefunds antes de tentar novamente para não estornar duas vezes.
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
motivo := "Desconto acordado"
cob, _, err := client.Payments.Refund(ctx, "pay_080225913252", asaas.PaymentRefundRequest{
	Value:       &parcial,
	Description: &motivo,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.Status)
```

### Payments.RefundBankSlip

Inicia o estorno de uma cobrança paga via boleto bancário e devolve o link onde o cliente informa a conta bancária para receber a devolução. Atenção: movimenta dinheiro e envolve o cliente final; não pode ser desfeito após concluído. Nunca é repetida automaticamente.

**Quando usar:** Para iniciar devolução de uma cobrança paga por boleto gerando o link onde o cliente informa a conta.

**Rota da API:** `POST /v3/payments/{id}/bankSlip/refund`

```go
func (s *PaymentsService) RefundBankSlip(ctx context.Context, id string) (PaymentBankSlipRefundResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança paga por boleto que será estornada. |

**Retorno:** `(PaymentBankSlipRefundResult, *Response, error)`. Retorna o endereço (URL) para enviar ao cliente preencher os dados bancários da devolução.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `RequestURL` | `string` | Link onde o cliente informa a conta bancária para receber a devolução. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confirme com Get se a cobrança é um boleto já pago e ainda não estornado.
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
res, _, err := client.Payments.RefundBankSlip(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.Restore

Recupera uma cobrança removida anteriormente, reativando o pagamento. Nunca é repetida automaticamente.

**Quando usar:** Para reativar uma cobrança removida que voltou a ser válida.

**Rota da API:** `POST /v3/payments/{id}/restore`

```go
func (s *PaymentsService) Restore(ctx context.Context, id string) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança removida que será restaurada. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança restaurada.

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

- `APIError`: Se receber ErrNotFound, confira o código da cobrança. Se receber ErrBadRequest, verifique com Get se ela já está ativa.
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
res, _, err := client.Payments.Restore(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.Simulate

Simula as taxas do Asaas e o valor líquido que você recebe para um valor de venda e formas de pagamento, sem criar cobrança real.

**Quando usar:** Para calcular antes da venda quanto sobra líquido em Pix, boleto e cartão parcelado.

**Rota da API:** `POST /v3/payments/simulate`

```go
func (s *PaymentsService) Simulate(ctx context.Context, in PaymentSimulateRequest) (PaymentSimulateResponse, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Value` | `Money` | Sim | Valor bruto da venda em reais (obrigatório). |
| `in.InstallmentCount` | `*int` | Não | Quantidade de parcelas para simular, quando parcelado. |
| `in.BillingTypes` | `[]BillingType` | Sim | Lista de meios de pagamento a simular, como PIX, BOLETO e CREDIT_CARD (obrigatório). |

**Retorno:** `(PaymentSimulateResponse, *Response, error)`. Retorna as taxas e valores líquidos estimados para cartão de crédito, boleto e Pix.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Value` | `Money` | Valor bruto simulado em reais. |
| `CreditCard` | `*PaymentSimulateCreditCard` | Simulação para cartão de crédito, quando solicitada. |
| `BankSlip` | `*PaymentSimulateBankSlip` | Simulação para boleto bancário, quando solicitada. |
| `Pix` | `*PaymentSimulatePix` | Simulação para Pix, quando solicitada. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, informe um valor positivo em reais e pelo menos um meio de pagamento válido em BillingTypes.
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
valor, _ := asaas.ParseMoney("1000.00", asaas.BRL)
sim, _, err := client.Payments.Simulate(ctx, asaas.PaymentSimulateRequest{
	Value:        valor,
	BillingTypes: []asaas.BillingType{asaas.BillingTypePix, asaas.BillingTypeBoleto},
})
if err != nil {
	return err
}
fmt.Println(sim.Pix.NetValue)
```

### Payments.Status

Consulta apenas o status atual de uma cobrança de forma rápida e leve.

**Quando usar:** Quando só precisar checar se a cobrança já foi paga, sem baixar o objeto completo.

**Rota da API:** `GET /v3/payments/{id}/status`

```go
func (s *PaymentsService) Status(ctx context.Context, id string) (PaymentStatusResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |

**Retorno:** `(PaymentStatusResult, *Response, error)`. Retorna uma estrutura contendo apenas o status atual da cobrança.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Status` | `PaymentStatus` | Situação atual da cobrança. |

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
res, _, err := client.Payments.Status(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.UndoReceivedInCash

Desfaz a baixa de recebimento em dinheiro de uma cobrança, fazendo ela voltar a ficar em aberto. Nunca é repetida automaticamente.

**Quando usar:** Se a baixa em dinheiro foi registrada por engano e a cobrança precisa voltar a ficar pendente.

**Rota da API:** `POST /v3/payments/{id}/undoReceivedInCash`

```go
func (s *PaymentsService) UndoReceivedInCash(ctx context.Context, id string) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança cuja baixa em dinheiro será desfeita. |

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança reaberta.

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

- `APIError`: Se receber ErrNotFound, confira o código. Se receber ErrBadRequest, confirme com Get se o status atual é RECEIVED_IN_CASH.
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
res, _, err := client.Payments.UndoReceivedInCash(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

### Payments.Update

Altera uma cobrança ainda não paga (como valor, vencimento, descrição, desconto, juros ou multa). Atenção: se o cliente estiver com avisos ativos, o Asaas pode notificar o cliente final sobre a alteração. Nunca é repetida automaticamente.

**Quando usar:** Para alterar vencimento, valor, descrição, desconto, juros, multa ou splits de uma cobrança em aberto.

**Rota da API:** `PUT /v3/payments/{id}`

```go
func (s *PaymentsService) Update(ctx context.Context, id string, in PaymentUpdate) (Payment, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança que será alterada (por exemplo, pay_080225913252). |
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

**Retorno:** `(Payment, *Response, error)`. Retorna a cobrança atualizada.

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

- `APIError`: Se receber ErrNotFound, confira o código da cobrança. Se receber ErrBadRequest, verifique com Get se a cobrança já foi paga ou se algum campo enviado é inválido.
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
valor, _ := asaas.ParseMoney("180.00", asaas.BRL)
venc, _ := asaas.ParseDate("2027-02-20")
cob, _, err := client.Payments.Update(ctx, "pay_080225913252", asaas.PaymentUpdate{
	BillingType: asaas.BillingTypePix,
	Value:       valor,
	DueDate:     venc,
})
if err != nil {
	return err
}
fmt.Println(cob.ID, cob.DueDate)
```

### Payments.UpdateDocument

Altera o tipo ou a regra de liberação (antes ou só após o pagamento) de um documento já anexado à cobrança. Nunca é repetida automaticamente.

**Quando usar:** Para mudar a categoria ou liberar um anexo para o cliente ver antes ou só após pagar.

**Rota da API:** `PUT /v3/payments/{id}/documents/{documentId}`

```go
func (s *PaymentsService) UpdateDocument(ctx context.Context, id, documentID string, in PaymentDocumentUpdate) (PaymentDocument, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |
| `documentID` | `string` | Sim | Código do documento anexado. |
| `in.AvailableAfterPayment` | `bool` | Sim | Altera se o arquivo fica disponível só após o pagamento. |
| `in.Type` | `PaymentDocumentType` | Sim | Altera a categoria do documento. |

**Retorno:** `(PaymentDocument, *Response, error)`. Retorna o documento atualizado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("paymentDocument"). |
| `ID` | `string` | Código único do documento anexado. |
| `Name` | `string` | Nome exibido para o documento. |
| `Type` | `PaymentDocumentType` | Categoria do documento (nota fiscal, contrato, mídia, documento ou outro). |
| `AvailableAfterPayment` | `bool` | Quando true, o cliente só acessa o arquivo depois de pagar a cobrança. |
| `File` | `*PaymentDocumentFile` | Metadados e links do arquivo enviado. |
| `Deleted` | `bool` | Indica se o documento foi removido. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira os códigos da cobrança e do documento com ListDocuments.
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
doc, _, err := client.Payments.UpdateDocument(ctx, "pay_080225913252", "doc_000001234567", asaas.PaymentDocumentUpdate{
	AvailableAfterPayment: false,
	Type:                  asaas.PaymentDocumentTypeInvoice,
})
if err != nil {
	return err
}
fmt.Println(doc.ID, doc.AvailableAfterPayment)
```

### Payments.UploadDocument

Envia um arquivo (por exemplo, PDF de nota fiscal ou contrato) e anexa à cobrança. Se AvailableAfterPayment for false, o cliente final pode ver o arquivo antes mesmo de pagar. Nunca é repetida automaticamente.

**Quando usar:** Para anexar PDF de contrato, recibo ou nota fiscal diretamente à fatura do cliente.

**Rota da API:** `POST /v3/payments/{id}/documents`

```go
func (s *PaymentsService) UploadDocument(ctx context.Context, id string, in PaymentDocumentUpload) (PaymentDocument, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança que receberá o anexo. |
| `in.AvailableAfterPayment` | `bool` | Não | Define se o cliente só pode ver o documento depois do pagamento (true) ou antes (false). |
| `in.Type` | `PaymentDocumentType` | Sim | Categoria do documento anexado (obrigatório). |
| `in.File.FieldName` | `string` | Não | Nome do campo de formulário multipart. |
| `in.File.FileName` | `string` | Não | Nome do arquivo enviado ao servidor. |
| `in.File.ContentType` | `string` | Não | Tipo MIME do arquivo (detectado automaticamente quando vazio). |
| `in.File.Size` | `int64` | Não | Tamanho exato em bytes (-1 quando desconhecido). |
| `in.File.Open` | `func() (io.ReadCloser, error)` | Não | Função que abre o arquivo sob demanda para leitura. |
| `in.File.Reader` | `io.Reader` | Não | Leitor direto de uso único com o conteúdo do arquivo. |

**Retorno:** `(PaymentDocument, *Response, error)`. Retorna os dados do documento anexado, incluindo links de visualização e download.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API ("paymentDocument"). |
| `ID` | `string` | Código único do documento anexado. |
| `Name` | `string` | Nome exibido para o documento. |
| `Type` | `PaymentDocumentType` | Categoria do documento (nota fiscal, contrato, mídia, documento ou outro). |
| `AvailableAfterPayment` | `bool` | Quando true, o cliente só acessa o arquivo depois de pagar a cobrança. |
| `File` | `*PaymentDocumentFile` | Metadados e links do arquivo enviado. |
| `Deleted` | `bool` | Indica se o documento foi removido. |

**Erros para tratar:**

- `APIError`: Se receber ErrMissingFileSource ou ErrInvalidFileName, corrija o UploadFile antes de enviar. Em ErrBadRequest, confira se o tipo e o tamanho do arquivo são aceitos pelo Asaas.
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
pdfBytes := []byte("%PDF-1.4")
arq := asaas.UploadFileFromBytes("contrato.pdf", pdfBytes)
doc, _, err := client.Payments.UploadDocument(ctx, "pay_080225913252", asaas.PaymentDocumentUpload{
	AvailableAfterPayment: true,
	Type:                  asaas.PaymentDocumentTypeContract,
	File:                  arq,
})
if err != nil {
	return err
}
fmt.Println(doc.ID, doc.Name)
```

### Payments.ViewingInfo

Informa se e quando o cliente final abriu a fatura ou visualizou o boleto bancário.

**Quando usar:** Para saber se o cliente já abriu o link da fatura ou visualizou o boleto bancário.

**Rota da API:** `GET /v3/payments/{id}/viewingInfo`

```go
func (s *PaymentsService) ViewingInfo(ctx context.Context, id string) (PaymentViewingInfo, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da cobrança no Asaas. |

**Retorno:** `(PaymentViewingInfo, *Response, error)`. Retorna as datas e horários da visualização da fatura e do boleto, quando houver.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `InvoiceViewedDate` | `string` | Data e hora em que o cliente abriu o link da fatura. |
| `BoletoViewedDate` | `string` | Data e hora em que o cliente abriu o PDF do boleto. |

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
res, _, err := client.Payments.ViewingInfo(ctx, "pay_080225913252")
if err != nil {
	return err
}
fmt.Println(res)
```

