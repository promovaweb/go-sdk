# Subscriptions (Asaas SDK para Go)

Gestão de assinaturas recorrentes, troca de cartão, listagem de cobranças geradas, carnê em PDF e configuração automática de notas fiscais.

### Subscriptions.All

Percorre automaticamente todas as assinaturas que atendem aos filtros.

**Quando usar:** Para sincronizar toda a base de assinaturas recorrentes com seu sistema de planos.

**Rota da API:** `GET /v3/subscriptions`

```go
func (s *SubscriptionsService) All(ctx context.Context, opts SubscriptionListOptions) iter.Seq2[Subscription, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Customer` | `string` | Não | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `opts.CustomerGroupName` | `string` | Não | Filtra assinaturas de clientes pertencentes ao grupo informado. |
| `opts.BillingType` | `BillingType` | Não | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `opts.Status` | `SubscriptionStatus` | Não | Situação atual do registro no seu ciclo de vida. |
| `opts.DeletedOnly` | `*bool` | Não | Quando true, retorna apenas registros marcados como removidos. |
| `opts.IncludeDeleted` | `*bool` | Não | Quando true, inclui também registros marcados como removidos. |
| `opts.ExternalReference` | `string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `opts.Order` | `string` | Não | Direção da ordenação: "asc" (crescente) ou "desc" (decrescente). |
| `opts.Sort` | `string` | Não | Campo usado para ordenar o resultado (por exemplo, "dueDate"). |

**Retorno:** `iter.Seq2[Subscription, error]`. Retorna um iterador Go (iter.Seq2) sobre as assinaturas.

**Erros para tratar:**

- `APIError`: Se receber ErrNoProgress ou ErrTooManyPages, ajuste os filtros ou MaxPages.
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
for item, err := range client.Subscriptions.All(ctx, asaas.SubscriptionListOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Subscriptions.AllInvoices

Percorre automaticamente todas as notas fiscais de uma assinatura.

**Quando usar:** Para exportar todas as notas fiscais geradas por uma assinatura.

**Rota da API:** `GET /v3/subscriptions/{id}/invoices`

```go
func (s *SubscriptionsService) AllInvoices(ctx context.Context, id string, opts SubscriptionListInvoicesOptions) iter.Seq2[SubscriptionInvoice, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.EffectiveDateFrom` | `Date` | Não | Data inicial de emissão da nota fiscal para filtro (AAAA-MM-DD, inclusive). |
| `opts.EffectiveDateTo` | `Date` | Não | Data final de emissão da nota fiscal para filtro (AAAA-MM-DD, inclusive). |
| `opts.ExternalReference` | `string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `opts.Status` | `InvoiceStatus` | Não | Situação atual do registro no seu ciclo de vida. |
| `opts.Customer` | `string` | Não | Código único do cliente no Asaas (por exemplo, cus_000005401844). |

**Retorno:** `iter.Seq2[SubscriptionInvoice, error]`. Retorna um iterador Go (iter.Seq2) sobre as notas fiscais.

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da assinatura.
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
for item, err := range client.Subscriptions.AllInvoices(ctx, "sub_000001234567", asaas.SubscriptionListInvoicesOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Subscriptions.AllPayments

Percorre automaticamente todas as cobranças geradas por uma assinatura.

**Quando usar:** Para conciliar todo o histórico de faturas geradas por uma assinatura.

**Rota da API:** `GET /v3/subscriptions/{id}/payments`

```go
func (s *SubscriptionsService) AllPayments(ctx context.Context, id string, opts SubscriptionListPaymentsOptions) iter.Seq2[Payment, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Status` | `PaymentStatus` | Não | Situação atual do registro no seu ciclo de vida. |

**Retorno:** `iter.Seq2[Payment, error]`. Retorna um iterador Go (iter.Seq2) sobre as cobranças da assinatura.

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da assinatura.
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
for item, err := range client.Subscriptions.AllPayments(ctx, "sub_000001234567", asaas.SubscriptionListPaymentsOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Subscriptions.Create

Cria uma nova assinatura recorrente que passa a gerar cobranças automaticamente conforme o ciclo escolhido. Atenção: se o cliente estiver com notificações ligadas, ele recebe avisos das faturas geradas. Nunca é repetida automaticamente.

**Quando usar:** Para iniciar uma cobrança recorrente (semanal, mensal, anual etc.) em Pix, boleto ou fatura.

**Rota da API:** `POST /v3/subscriptions`

```go
func (s *SubscriptionsService) Create(ctx context.Context, in SubscriptionCreate) (Subscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Customer` | `string` | Sim | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `in.BillingType` | `BillingType` | Sim | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `in.Value` | `Money` | Sim | Valor em reais da operação (ou código da opção selecionada). |
| `in.NextDueDate` | `Date` | Sim | Data do próximo vencimento no formato AAAA-MM-DD. |
| `in.Cycle` | `SubscriptionCycle` | Sim | Periodicidade de cobrança recorrente (semanal, mensal, trimestral, anual, etc.). |
| `in.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.EndDate` | `*Date` | Não | Data final opcional da recorrência ou validade (AAAA-MM-DD). |
| `in.MaxPayments` | `*int` | Não | Limite máximo de cobranças que a assinatura gera antes de encerrar. |
| `in.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Discount.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de desconto, conforme o campo Type. |
| `in.Discount.DueDateLimitDays` | `*int` | Não | Quantos dias antes do vencimento o desconto ainda vale (0 significa até o dia do vencimento). |
| `in.Discount.Type` | `*DiscountType` | Não | Define se o desconto é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Interest.Value` | `*Decimal` | Não | Percentual de juros ao mês aplicado sobre o valor em atraso. |
| `in.Fine.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de multa por atraso. |
| `in.Fine.Type` | `*FineType` | Não | Define se a multa é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Split.WalletID` | `string` | Sim | Código único da carteira Asaas usada em splits e transferências internas. |
| `in.Split.FixedValue` | `*Money` | Não | Valor fixo em reais destinado ao repasse (split). |
| `in.Split.PercentualValue` | `*Decimal` | Não | Percentual líquido destinado ao repasse (split). |
| `in.Split.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Split.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.Callback.SuccessURL` | `string` | Sim | Endereço (URL) do seu site para onde o cliente é levado após pagar. |
| `in.Callback.AutoRedirect` | `*bool` | Não | Quando true, redireciona o cliente automaticamente sem precisar clicar no botão da fatura. |
| `in.PixAutomaticAuthorizationMode` | `*string` | Não | Modo de autorização do Pix Automático na assinatura. |

**Retorno:** `(Subscription, *Response, error)`. Retorna a assinatura criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Customer` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `PaymentLink` | `string` | Código do link de pagamento que originou a cobrança ou parcelamento. |
| `CheckoutSession` | `string` | Código da sessão de checkout vinculada, quando houver. |
| `BillingType` | `BillingType` | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NextDueDate` | `Date` | Data do próximo vencimento no formato AAAA-MM-DD. |
| `EndDate` | `Date` | Data final opcional da recorrência ou validade (AAAA-MM-DD). |
| `Cycle` | `SubscriptionCycle` | Periodicidade de cobrança recorrente (semanal, mensal, trimestral, anual, etc.). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `Status` | `SubscriptionStatus` | Situação atual do registro no seu ciclo de vida. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `MaxPayments` | `*int` | Limite máximo de cobranças que a assinatura gera antes de encerrar. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `Discount` | `*PaymentDiscount` | Valor ou regra de desconto aplicada. |
| `Fine` | `*PaymentFine` | Valor ou regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Valor ou regra de juros por atraso. |
| `Split` | `[]SubscriptionSplit` | Lista de regras de divisão (split) configuradas no recurso. |
| `CreditCard` | `*CreditCardInfo` | Dados ou configurações de cartão de crédito (limites, taxas ou dados do cartão). |
| `PixAutomaticAuthorizationMode` | `string` | Modo de autorização do Pix Automático na assinatura. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira cliente, ciclo, valor e primeiro vencimento. Em erro de rede ou 5xx, consulte List antes de tentar novamente.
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
valor, _ := asaas.ParseMoney("199.00", asaas.BRL)
prox, _ := asaas.ParseDate("2027-02-05")
sub, _, err := client.Subscriptions.Create(ctx, asaas.SubscriptionCreate{
	Customer:    "cus_000005401844",
	BillingType: asaas.BillingTypePix,
	Value:       valor,
	NextDueDate: prox,
	Cycle:       asaas.SubscriptionCycleMonthly,
})
if err != nil {
	return err
}
fmt.Println(sub.ID, sub.Status)
```

### Subscriptions.CreateInvoiceSettings

Configura a emissão automática de notas fiscais para as cobranças de uma assinatura. Nunca é repetida automaticamente.

**Quando usar:** Para ativar a emissão automática de NFSe em cada cobrança futura da assinatura.

**Rota da API:** `POST /v3/subscriptions/{id}/invoiceSettings`

```go
func (s *SubscriptionsService) CreateInvoiceSettings(ctx context.Context, id string, in SubscriptionInvoiceSettingsCreate) (SubscriptionInvoiceSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |
| `in.MunicipalServiceID` | `string` | Não | Identificador interno do serviço municipal no catálogo do Asaas. |
| `in.MunicipalServiceCode` | `string` | Não | Código do serviço municipal conforme tabela da prefeitura. |
| `in.MunicipalServiceName` | `string` | Não | Descrição do serviço municipal escolhida na nota fiscal (obrigatório). |
| `in.Deductions` | `*Money` | Não | Valor de deduções fiscais em reais na nota fiscal. |
| `in.EffectiveDatePeriod` | `string` | Não | Momento em que a nota fiscal da assinatura é emitida (por exemplo, na confirmação do pagamento ou antes do vencimento). |
| `in.DaysBeforeDueDate` | `*int` | Não | Quantos dias antes do vencimento a nota fiscal automática deve ser emitida. |
| `in.ReceivedOnly` | `*bool` | Não | Quando true, só emite a nota fiscal depois que a cobrança for paga. |
| `in.Observations` | `*string` | Não | Observações impressas na nota fiscal ou anotações do registro. |
| `in.UpdatePayment` | `*bool` | Não | Quando true, atualiza o valor da cobrança vinculada para refletir retenções da nota fiscal. |
| `in.Taxes.RetainISS` | `bool` | Sim | Indica se o ISS é retido na fonte pelo tomador do serviço. |
| `in.Taxes.ISS` | `Decimal` | Sim | Percentual do Imposto Sobre Serviços aplicado pela prefeitura. |
| `in.Taxes.COFINS` | `Decimal` | Sim | Percentual da Contribuição para Financiamento da Seguridade Social na nota fiscal. |
| `in.Taxes.CSLL` | `Decimal` | Sim | Percentual da Contribuição Social sobre o Lucro Líquido retido na nota. |
| `in.Taxes.INSS` | `Decimal` | Sim | Percentual da contribuição previdenciária retida na nota fiscal. |
| `in.Taxes.IR` | `Decimal` | Sim | Alíquota percentual de retenção de Imposto de Renda (IR). |
| `in.Taxes.PIS` | `Decimal` | Sim | Percentual do Programa de Integração Social aplicado na nota fiscal. |
| `in.Taxes.NBSCode` | `*string` | Não | Código da Nomenclatura Brasileira de Serviços (NBS). |
| `in.Taxes.FederalServiceTaxCode` | `*string` | Não | Código opcional de tributação nacional do serviço. |
| `in.Taxes.OperationCofins` | `*Decimal` | Não | Alíquota percentual de COFINS específica da operação. |
| `in.Taxes.OperationIndicatorCode` | `*string` | Não | Código indicador da operação fiscal. |
| `in.Taxes.OperationPis` | `*Decimal` | Não | Alíquota percentual de PIS específica da operação. |
| `in.Taxes.OperationTypeCode` | `*int` | Não | Código numérico do tipo de operação fiscal. |
| `in.Taxes.PisCofinsRetentionType` | `*string` | Não | Código do tipo de retenção de PIS/COFINS. |
| `in.Taxes.PisCofinsTaxStatus` | `*string` | Não | Código de situação tributária (CST) de PIS/COFINS. |
| `in.Taxes.RealEstateInfo.CIBCode` | `*string` | Não | Código do Cadastro Imobiliário Brasileiro (CIB) para serviços imobiliários. |
| `in.Taxes.RealEstateInfo.FiscalPropertyRegistration` | `*string` | Não | Inscrição imobiliária municipal para serviços ligados a imóveis. |
| `in.Taxes.RealEstateInfo.Address` | `*string` | Não | Nome da rua, avenida ou logradouro do endereço. |
| `in.Taxes.RealEstateInfo.AddressNumber` | `*string` | Não | Número do imóvel no endereço. |
| `in.Taxes.RealEstateInfo.Complement` | `*string` | Não | Informação adicional do endereço, como apartamento, sala, conjunto ou bloco. |
| `in.Taxes.RealEstateInfo.Province` | `*string` | Não | Bairro ou distrito do endereço. |
| `in.Taxes.RealEstateInfo.PostalCode` | `*string` | Não | CEP do endereço, só com números. |
| `in.Taxes.RealEstateInfo.City` | `*int64` | Não | Código numérico interno da cidade no Asaas (ou objeto completo da cidade). |
| `in.Taxes.TaxClassificationCode` | `*string` | Não | Código de classificação tributária da reforma tributária. |
| `in.Taxes.TaxSituationCode` | `*string` | Não | Filtra classificações tributárias pelo código da situação tributária. |

**Retorno:** `(SubscriptionInvoiceSettings, *Response, error)`. Retorna a configuração de nota fiscal criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MunicipalServiceID` | `string` | Identificador interno do serviço municipal no catálogo do Asaas. |
| `MunicipalServiceCode` | `string` | Código do serviço municipal conforme tabela da prefeitura. |
| `MunicipalServiceName` | `string` | Descrição do serviço municipal escolhida na nota fiscal (obrigatório). |
| `Deductions` | `*Money` | Valor de deduções fiscais em reais na nota fiscal. |
| `EffectiveDatePeriod` | `string` | Momento em que a nota fiscal da assinatura é emitida (por exemplo, na confirmação do pagamento ou antes do vencimento). |
| `InvoiceCreationPeriod` | `string` | Momento configurado para emissão automática das notas fiscais da assinatura. |
| `DaysBeforeDueDate` | `*int` | Quantos dias antes do vencimento a nota fiscal automática deve ser emitida. |
| `ReceivedOnly` | `*bool` | Quando true, só emite a nota fiscal depois que a cobrança for paga. |
| `Observations` | `*string` | Observações impressas na nota fiscal ou anotações do registro. |
| `UpdatePayment` | `*bool` | Quando true, atualiza o valor da cobrança vinculada para refletir retenções da nota fiscal. |
| `Taxes` | `*SubscriptionInvoiceTaxes` | Alíquotas e regras de impostos da nota fiscal. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira os códigos de serviço municipal e impostos.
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
cfg, _, err := client.Subscriptions.CreateInvoiceSettings(ctx, "sub_000001234567", asaas.SubscriptionInvoiceSettingsCreate{
	MunicipalServiceID:   "12345",
	MunicipalServiceCode: "01.01",
	MunicipalServiceName: "Analise e desenvolvimento de sistemas",
	EffectiveDatePeriod:  "ON_PAYMENT_CONFIRMATION",
})
if err != nil {
	return err
}
fmt.Println(cfg.MunicipalServiceName)
```

### Subscriptions.CreateWithCreditCard

Cria uma assinatura recorrente já cobrando no cartão de crédito informado. Atenção: movimenta dinheiro no cartão do cliente e pode avisar o cliente final. Nunca é repetida automaticamente.

**Quando usar:** Para iniciar uma assinatura recorrente já cobrando no cartão de crédito informado.

**Rota da API:** `POST /v3/subscriptions/`

```go
func (s *SubscriptionsService) CreateWithCreditCard(ctx context.Context, in SubscriptionCreateWithCreditCard) (Subscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Customer` | `string` | Sim | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `in.BillingType` | `BillingType` | Sim | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `in.Value` | `Money` | Sim | Valor em reais da operação (ou código da opção selecionada). |
| `in.NextDueDate` | `Date` | Sim | Data do próximo vencimento no formato AAAA-MM-DD. |
| `in.Cycle` | `SubscriptionCycle` | Sim | Periodicidade de cobrança recorrente (semanal, mensal, trimestral, anual, etc.). |
| `in.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.EndDate` | `*Date` | Não | Data final opcional da recorrência ou validade (AAAA-MM-DD). |
| `in.MaxPayments` | `*int` | Não | Limite máximo de cobranças que a assinatura gera antes de encerrar. |
| `in.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Discount.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de desconto, conforme o campo Type. |
| `in.Discount.DueDateLimitDays` | `*int` | Não | Quantos dias antes do vencimento o desconto ainda vale (0 significa até o dia do vencimento). |
| `in.Discount.Type` | `*DiscountType` | Não | Define se o desconto é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Interest.Value` | `*Decimal` | Não | Percentual de juros ao mês aplicado sobre o valor em atraso. |
| `in.Fine.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de multa por atraso. |
| `in.Fine.Type` | `*FineType` | Não | Define se a multa é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Split.WalletID` | `string` | Sim | Código único da carteira Asaas usada em splits e transferências internas. |
| `in.Split.FixedValue` | `*Money` | Não | Valor fixo em reais destinado ao repasse (split). |
| `in.Split.PercentualValue` | `*Decimal` | Não | Percentual líquido destinado ao repasse (split). |
| `in.Split.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Split.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.Callback.SuccessURL` | `string` | Sim | Endereço (URL) do seu site para onde o cliente é levado após pagar. |
| `in.Callback.AutoRedirect` | `*bool` | Não | Quando true, redireciona o cliente automaticamente sem precisar clicar no botão da fatura. |
| `in.PixAutomaticAuthorizationMode` | `*string` | Não | Modo de autorização do Pix Automático na assinatura. |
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
| `in.RemoteIP` | `string` | Sim | Endereço IP do comprador no momento da transação, exigido pelo antifraude. |

**Retorno:** `(Subscription, *Response, error)`. Retorna a assinatura criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Customer` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `PaymentLink` | `string` | Código do link de pagamento que originou a cobrança ou parcelamento. |
| `CheckoutSession` | `string` | Código da sessão de checkout vinculada, quando houver. |
| `BillingType` | `BillingType` | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NextDueDate` | `Date` | Data do próximo vencimento no formato AAAA-MM-DD. |
| `EndDate` | `Date` | Data final opcional da recorrência ou validade (AAAA-MM-DD). |
| `Cycle` | `SubscriptionCycle` | Periodicidade de cobrança recorrente (semanal, mensal, trimestral, anual, etc.). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `Status` | `SubscriptionStatus` | Situação atual do registro no seu ciclo de vida. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `MaxPayments` | `*int` | Limite máximo de cobranças que a assinatura gera antes de encerrar. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `Discount` | `*PaymentDiscount` | Valor ou regra de desconto aplicada. |
| `Fine` | `*PaymentFine` | Valor ou regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Valor ou regra de juros por atraso. |
| `Split` | `[]SubscriptionSplit` | Lista de regras de divisão (split) configuradas no recurso. |
| `CreditCard` | `*CreditCardInfo` | Dados ou configurações de cartão de crédito (limites, taxas ou dados do cartão). |
| `PixAutomaticAuthorizationMode` | `string` | Modo de autorização do Pix Automático na assinatura. |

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
valor, _ := asaas.ParseMoney("199.00", asaas.BRL)
prox, _ := asaas.ParseDate("2027-02-05")
token := "tok_card_exemplo"
sub, _, err := client.Subscriptions.CreateWithCreditCard(ctx, asaas.SubscriptionCreateWithCreditCard{
	Customer:        "cus_000005401844",
	BillingType:     asaas.BillingTypeCreditCard,
	Value:           valor,
	NextDueDate:     prox,
	Cycle:           asaas.SubscriptionCycleMonthly,
	CreditCardToken: &token,
	RemoteIP:        "198.51.100.10",
})
if err != nil {
	return err
}
fmt.Println(sub.ID, sub.Status)
```

### Subscriptions.Delete

Remove uma assinatura recorrente, interrompendo a geração de novas cobranças futuras. Não pode ser desfeito. Nunca é repetida automaticamente.

**Quando usar:** Para encerrar definitivamente uma assinatura quando o cliente cancela o plano.

**Rota da API:** `DELETE /v3/subscriptions/{id}`

```go
func (s *SubscriptionsService) Delete(ctx context.Context, id string) (SubscriptionDeleteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura a remover. |

**Retorno:** `(SubscriptionDeleteResult, *Response, error)`. Retorna o código da assinatura recorrente removida e Deleted igual a true.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da assinatura.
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
res, _, err := client.Subscriptions.Delete(ctx, "sub_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Subscriptions.DeleteInvoiceSettings

Remove a emissão automática de notas fiscais de uma assinatura. Não pode ser desfeito (exige recriar a configuração). Nunca é repetida automaticamente.

**Quando usar:** Para desligar definitivamente a emissão automática de notas fiscais na assinatura.

**Rota da API:** `DELETE /v3/subscriptions/{id}/invoiceSettings`

```go
func (s *SubscriptionsService) DeleteInvoiceSettings(ctx context.Context, id string) (SubscriptionDeleteResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |

**Retorno:** `(SubscriptionDeleteResult, *Response, error)`. Retorna confirmação da remoção da configuração automática de nota fiscal da assinatura.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira se a assinatura possuía configuração fiscal.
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
res, _, err := client.Subscriptions.DeleteInvoiceSettings(ctx, "sub_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Subscriptions.Get

Consulta os detalhes de uma assinatura recorrente pelo código dela.

**Quando usar:** Para consultar ciclo, próximo vencimento, valor, descontos e status de uma assinatura.

**Rota da API:** `GET /v3/subscriptions/{id}`

```go
func (s *SubscriptionsService) Get(ctx context.Context, id string) (Subscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único da assinatura no Asaas. |

**Retorno:** `(Subscription, *Response, error)`. Retorna cliente, valor, ciclo, próximo vencimento, status e descontos da assinatura.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Customer` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `PaymentLink` | `string` | Código do link de pagamento que originou a cobrança ou parcelamento. |
| `CheckoutSession` | `string` | Código da sessão de checkout vinculada, quando houver. |
| `BillingType` | `BillingType` | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NextDueDate` | `Date` | Data do próximo vencimento no formato AAAA-MM-DD. |
| `EndDate` | `Date` | Data final opcional da recorrência ou validade (AAAA-MM-DD). |
| `Cycle` | `SubscriptionCycle` | Periodicidade de cobrança recorrente (semanal, mensal, trimestral, anual, etc.). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `Status` | `SubscriptionStatus` | Situação atual do registro no seu ciclo de vida. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `MaxPayments` | `*int` | Limite máximo de cobranças que a assinatura gera antes de encerrar. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `Discount` | `*PaymentDiscount` | Valor ou regra de desconto aplicada. |
| `Fine` | `*PaymentFine` | Valor ou regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Valor ou regra de juros por atraso. |
| `Split` | `[]SubscriptionSplit` | Lista de regras de divisão (split) configuradas no recurso. |
| `CreditCard` | `*CreditCardInfo` | Dados ou configurações de cartão de crédito (limites, taxas ou dados do cartão). |
| `PixAutomaticAuthorizationMode` | `string` | Modo de autorização do Pix Automático na assinatura. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da assinatura.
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
res, _, err := client.Subscriptions.Get(ctx, "sub_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Subscriptions.GetInvoiceSettings

Consulta a regra de emissão automática de nota fiscal configurada em uma assinatura.

**Quando usar:** Para conferir se a assinatura já está configurada para emitir nota fiscal automaticamente.

**Rota da API:** `GET /v3/subscriptions/{id}/invoiceSettings`

```go
func (s *SubscriptionsService) GetInvoiceSettings(ctx context.Context, id string) (SubscriptionInvoiceSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |

**Retorno:** `(SubscriptionInvoiceSettings, *Response, error)`. Retorna serviço municipal, impostos e momento de emissão automática.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MunicipalServiceID` | `string` | Identificador interno do serviço municipal no catálogo do Asaas. |
| `MunicipalServiceCode` | `string` | Código do serviço municipal conforme tabela da prefeitura. |
| `MunicipalServiceName` | `string` | Descrição do serviço municipal escolhida na nota fiscal (obrigatório). |
| `Deductions` | `*Money` | Valor de deduções fiscais em reais na nota fiscal. |
| `EffectiveDatePeriod` | `string` | Momento em que a nota fiscal da assinatura é emitida (por exemplo, na confirmação do pagamento ou antes do vencimento). |
| `InvoiceCreationPeriod` | `string` | Momento configurado para emissão automática das notas fiscais da assinatura. |
| `DaysBeforeDueDate` | `*int` | Quantos dias antes do vencimento a nota fiscal automática deve ser emitida. |
| `ReceivedOnly` | `*bool` | Quando true, só emite a nota fiscal depois que a cobrança for paga. |
| `Observations` | `*string` | Observações impressas na nota fiscal ou anotações do registro. |
| `UpdatePayment` | `*bool` | Quando true, atualiza o valor da cobrança vinculada para refletir retenções da nota fiscal. |
| `Taxes` | `*SubscriptionInvoiceTaxes` | Alíquotas e regras de impostos da nota fiscal. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, a assinatura não existe ou ainda não tem emissão automática configurada.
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
res, _, err := client.Subscriptions.GetInvoiceSettings(ctx, "sub_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Subscriptions.List

Lista em páginas as assinaturas da conta com filtros por cliente, status, ciclo, meio de pagamento ou referência externa.

**Quando usar:** Para listar em páginas assinaturas filtrando por cliente, status, meio de pagamento ou referência.

**Rota da API:** `GET /v3/subscriptions`

```go
func (s *SubscriptionsService) List(ctx context.Context, opts SubscriptionListOptions) (Page[Subscription], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Customer` | `string` | Não | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `opts.CustomerGroupName` | `string` | Não | Filtra assinaturas de clientes pertencentes ao grupo informado. |
| `opts.BillingType` | `BillingType` | Não | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `opts.Status` | `SubscriptionStatus` | Não | Situação atual do registro no seu ciclo de vida. |
| `opts.DeletedOnly` | `*bool` | Não | Quando true, retorna apenas registros marcados como removidos. |
| `opts.IncludeDeleted` | `*bool` | Não | Quando true, inclui também registros marcados como removidos. |
| `opts.ExternalReference` | `string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `opts.Order` | `string` | Não | Direção da ordenação: "asc" (crescente) ou "desc" (decrescente). |
| `opts.Sort` | `string` | Não | Campo usado para ordenar o resultado (por exemplo, "dueDate"). |

**Retorno:** `(Page[Subscription], *Response, error)`. Retorna uma página de assinaturas.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise os filtros enviados.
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
page, _, err := client.Subscriptions.List(ctx, asaas.SubscriptionListOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Subscriptions.ListInvoices

Lista em páginas as notas fiscais emitidas ou agendadas para uma assinatura.

**Quando usar:** Para listar em páginas as notas fiscais emitidas ou agendadas de uma assinatura.

**Rota da API:** `GET /v3/subscriptions/{id}/invoices`

```go
func (s *SubscriptionsService) ListInvoices(ctx context.Context, id string, opts SubscriptionListInvoicesOptions) (Page[SubscriptionInvoice], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.EffectiveDateFrom` | `Date` | Não | Data inicial de emissão da nota fiscal para filtro (AAAA-MM-DD, inclusive). |
| `opts.EffectiveDateTo` | `Date` | Não | Data final de emissão da nota fiscal para filtro (AAAA-MM-DD, inclusive). |
| `opts.ExternalReference` | `string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `opts.Status` | `InvoiceStatus` | Não | Situação atual do registro no seu ciclo de vida. |
| `opts.Customer` | `string` | Não | Código único do cliente no Asaas (por exemplo, cus_000005401844). |

**Retorno:** `(Page[SubscriptionInvoice], *Response, error)`. Retorna uma página de notas fiscais da assinatura.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da assinatura.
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
page, _, err := client.Subscriptions.ListInvoices(ctx, "sub_000001234567", asaas.SubscriptionListInvoicesOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Subscriptions.ListPayments

Lista em páginas as cobranças já geradas por uma assinatura.

**Quando usar:** Para listar em páginas todas as faturas já geradas por uma assinatura.

**Rota da API:** `GET /v3/subscriptions/{id}/payments`

```go
func (s *SubscriptionsService) ListPayments(ctx context.Context, id string, opts SubscriptionListPaymentsOptions) (Page[Payment], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.Status` | `PaymentStatus` | Não | Situação atual do registro no seu ciclo de vida. |

**Retorno:** `(Page[Payment], *Response, error)`. Retorna uma página de cobranças (Payment) da assinatura.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da assinatura.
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
page, _, err := client.Subscriptions.ListPayments(ctx, "sub_000001234567", asaas.SubscriptionListPaymentsOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Subscriptions.PaymentBook

Baixa o carnê em PDF de uma assinatura gravando diretamente em um io.Writer, sem carregar o arquivo inteiro na memória.

**Quando usar:** Para transmitir o carnê anual ou mensal da assinatura em PDF direto pela rede.

**Rota da API:** `GET /v3/subscriptions/{id}/paymentBook`

```go
func (s *SubscriptionsService) PaymentBook(ctx context.Context, id string, opts SubscriptionPaymentBookOptions, dst io.Writer) (DownloadMetadata, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |
| `opts.Month` | `int` | Não | Mês inicial do carnê de assinatura (1 a 12). |
| `opts.Year` | `int` | Não | Ano de referência do carnê de assinatura (por exemplo, 2027). |
| `opts.Sort` | `string` | Não | Campo usado para ordenar o resultado (por exemplo, "dueDate"). |
| `opts.Order` | `string` | Não | Direção da ordenação: "asc" (crescente) ou "desc" (decrescente). |
| `opts.Download.MaxBytes` | `int64` | Não | Limite máximo de bytes aceitos no download (padrão 50 MiB). |
| `opts.Download.Overwrite` | `bool` | Não | Quando true, permite sobrescrever um arquivo já existente no destino. |
| `dst` | `io.Writer` | Sim | Destino (io.Writer) onde os bytes do PDF serão gravados. |

**Retorno:** `(DownloadMetadata, *Response, error)`. Retorna DownloadMetadata do PDF baixado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `BytesWritten` | `int64` | Total de bytes gravados no destino. |
| `ContentType` | `string` | Tipo MIME do arquivo retornado pelo servidor (por exemplo, application/pdf). |
| `Filename` | `string` | Nome de arquivo validado extraído da resposta. |

**Erros para tratar:**

- `APIError`: Se receber ErrFileTooLarge, aumente MaxBytes. Se receber ErrNotFound, confira o código da assinatura.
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
meta, _, err := client.Subscriptions.PaymentBook(ctx, "sub_000001234567", asaas.SubscriptionPaymentBookOptions{
	Month: 2,
	Year:  2027,
}, &buf)
if err != nil {
	return err
}
fmt.Println(meta.Filename, meta.BytesWritten)
```

### Subscriptions.SavePaymentBook

Baixa o carnê em PDF de uma assinatura e salva de forma atômica em um arquivo local no disco.

**Quando usar:** Para salvar o carnê em PDF da assinatura diretamente em arquivo local.

**Rota da API:** `GET /v3/subscriptions/{id}/paymentBook`

```go
func (s *SubscriptionsService) SavePaymentBook(ctx context.Context, id string, opts SubscriptionPaymentBookOptions, destPath string) (DownloadMetadata, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |
| `opts.Month` | `int` | Não | Mês inicial do carnê de assinatura (1 a 12). |
| `opts.Year` | `int` | Não | Ano de referência do carnê de assinatura (por exemplo, 2027). |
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
meta, _, err := client.Subscriptions.SavePaymentBook(ctx, "sub_000001234567", asaas.SubscriptionPaymentBookOptions{
	Month: 2,
	Year:  2027,
}, "carne.pdf")
if err != nil {
	return err
}
fmt.Println(meta.Filename, meta.BytesWritten)
```

### Subscriptions.Update

Altera valor, ciclo, vencimento, status, forma de pagamento ou descontos de uma assinatura. Pode atualizar também cobranças pendentes quando UpdatePendingPayments for true. Nunca é repetida automaticamente.

**Quando usar:** Para reajustar preço, trocar ciclo, mudar vencimento ou pausar uma assinatura ativa.

**Rota da API:** `PUT /v3/subscriptions/{id}`

```go
func (s *SubscriptionsService) Update(ctx context.Context, id string, in SubscriptionUpdate) (Subscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura a alterar. |
| `in.BillingType` | `*BillingType` | Não | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `in.Status` | `*SubscriptionStatus` | Não | Situação atual do registro no seu ciclo de vida. |
| `in.NextDueDate` | `*Date` | Não | Data do próximo vencimento no formato AAAA-MM-DD. |
| `in.Discount.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de desconto, conforme o campo Type. |
| `in.Discount.DueDateLimitDays` | `*int` | Não | Quantos dias antes do vencimento o desconto ainda vale (0 significa até o dia do vencimento). |
| `in.Discount.Type` | `*DiscountType` | Não | Define se o desconto é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Interest.Value` | `*Decimal` | Não | Percentual de juros ao mês aplicado sobre o valor em atraso. |
| `in.Fine.Value` | `*Decimal` | Não | Valor fixo em reais ou percentual de multa por atraso. |
| `in.Fine.Type` | `*FineType` | Não | Define se a multa é em valor fixo (FIXED) ou percentual (PERCENTAGE). |
| `in.Cycle` | `*SubscriptionCycle` | Não | Periodicidade de cobrança recorrente (semanal, mensal, trimestral, anual, etc.). |
| `in.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.EndDate` | `*Date` | Não | Data final opcional da recorrência ou validade (AAAA-MM-DD). |
| `in.UpdatePendingPayments` | `*bool` | Não | Quando true, aplica as alterações da assinatura também nas cobranças que já estão em aberto. |
| `in.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Split.WalletID` | `string` | Sim | Código único da carteira Asaas usada em splits e transferências internas. |
| `in.Split.FixedValue` | `*Money` | Não | Valor fixo em reais destinado ao repasse (split). |
| `in.Split.PercentualValue` | `*Decimal` | Não | Percentual líquido destinado ao repasse (split). |
| `in.Split.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Split.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.Callback.SuccessURL` | `string` | Sim | Endereço (URL) do seu site para onde o cliente é levado após pagar. |
| `in.Callback.AutoRedirect` | `*bool` | Não | Quando true, redireciona o cliente automaticamente sem precisar clicar no botão da fatura. |

**Retorno:** `(Subscription, *Response, error)`. Retorna a assinatura atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Customer` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `PaymentLink` | `string` | Código do link de pagamento que originou a cobrança ou parcelamento. |
| `CheckoutSession` | `string` | Código da sessão de checkout vinculada, quando houver. |
| `BillingType` | `BillingType` | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NextDueDate` | `Date` | Data do próximo vencimento no formato AAAA-MM-DD. |
| `EndDate` | `Date` | Data final opcional da recorrência ou validade (AAAA-MM-DD). |
| `Cycle` | `SubscriptionCycle` | Periodicidade de cobrança recorrente (semanal, mensal, trimestral, anual, etc.). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `Status` | `SubscriptionStatus` | Situação atual do registro no seu ciclo de vida. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `MaxPayments` | `*int` | Limite máximo de cobranças que a assinatura gera antes de encerrar. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `Discount` | `*PaymentDiscount` | Valor ou regra de desconto aplicada. |
| `Fine` | `*PaymentFine` | Valor ou regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Valor ou regra de juros por atraso. |
| `Split` | `[]SubscriptionSplit` | Lista de regras de divisão (split) configuradas no recurso. |
| `CreditCard` | `*CreditCardInfo` | Dados ou configurações de cartão de crédito (limites, taxas ou dados do cartão). |
| `PixAutomaticAuthorizationMode` | `string` | Modo de autorização do Pix Automático na assinatura. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound ou ErrBadRequest, confira o código e os novos valores.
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
st := asaas.SubscriptionStatusInactive
sub, _, err := client.Subscriptions.Update(ctx, "sub_000001234567", asaas.SubscriptionUpdate{
	Status: &st,
})
if err != nil {
	return err
}
fmt.Println(sub.ID, sub.Status)
```

### Subscriptions.UpdateCreditCard

Substitui o cartão de crédito cadastrado em uma assinatura recorrente. Nunca é repetida automaticamente.

**Quando usar:** Quando o cartão do assinante vence ou é trocado e você precisa atualizar o cartão sem recriar a assinatura.

**Rota da API:** `POST /v3/subscriptions/{id}/updateCreditCard`

```go
func (s *SubscriptionsService) UpdateCreditCard(ctx context.Context, id string, in SubscriptionUpdateCreditCard) (Subscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |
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
| `in.RemoteIP` | `string` | Sim | Endereço IP do comprador no momento da transação, exigido pelo antifraude. |

**Retorno:** `(Subscription, *Response, error)`. Retorna a assinatura com o novo cartão vinculado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Customer` | `string` | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `PaymentLink` | `string` | Código do link de pagamento que originou a cobrança ou parcelamento. |
| `CheckoutSession` | `string` | Código da sessão de checkout vinculada, quando houver. |
| `BillingType` | `BillingType` | Meio de pagamento (PIX, BOLETO, CREDIT_CARD, UNDEFINED, etc.). |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NextDueDate` | `Date` | Data do próximo vencimento no formato AAAA-MM-DD. |
| `EndDate` | `Date` | Data final opcional da recorrência ou validade (AAAA-MM-DD). |
| `Cycle` | `SubscriptionCycle` | Periodicidade de cobrança recorrente (semanal, mensal, trimestral, anual, etc.). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `Status` | `SubscriptionStatus` | Situação atual do registro no seu ciclo de vida. |
| `Deleted` | `bool` | Indica se o registro foi removido (exclusão lógica). |
| `MaxPayments` | `*int` | Limite máximo de cobranças que a assinatura gera antes de encerrar. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `Discount` | `*PaymentDiscount` | Valor ou regra de desconto aplicada. |
| `Fine` | `*PaymentFine` | Valor ou regra de multa por atraso. |
| `Interest` | `*PaymentInterest` | Valor ou regra de juros por atraso. |
| `Split` | `[]SubscriptionSplit` | Lista de regras de divisão (split) configuradas no recurso. |
| `CreditCard` | `*CreditCardInfo` | Dados ou configurações de cartão de crédito (limites, taxas ou dados do cartão). |
| `PixAutomaticAuthorizationMode` | `string` | Modo de autorização do Pix Automático na assinatura. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise os dados do novo cartão e do titular.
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
token := "tok_card_novo"
sub, _, err := client.Subscriptions.UpdateCreditCard(ctx, "sub_000001234567", asaas.SubscriptionUpdateCreditCard{
	CreditCardToken: &token,
	RemoteIP:        "198.51.100.10",
})
if err != nil {
	return err
}
fmt.Println(sub.ID)
```

### Subscriptions.UpdateInvoiceSettings

Altera a configuração de emissão automática de notas fiscais de uma assinatura. Nunca é repetida automaticamente.

**Quando usar:** Para alterar alíquotas, serviço municipal ou momento de emissão das notas automáticas da assinatura.

**Rota da API:** `PUT /v3/subscriptions/{id}/invoiceSettings`

```go
func (s *SubscriptionsService) UpdateInvoiceSettings(ctx context.Context, id string, in SubscriptionInvoiceSettingsUpdate) (SubscriptionInvoiceSettings, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da assinatura. |
| `in.Deductions` | `*Money` | Não | Valor de deduções fiscais em reais na nota fiscal. |
| `in.EffectiveDatePeriod` | `string` | Não | Momento em que a nota fiscal da assinatura é emitida (por exemplo, na confirmação do pagamento ou antes do vencimento). |
| `in.DaysBeforeDueDate` | `*int` | Não | Quantos dias antes do vencimento a nota fiscal automática deve ser emitida. |
| `in.ReceivedOnly` | `*bool` | Não | Quando true, só emite a nota fiscal depois que a cobrança for paga. |
| `in.Observations` | `*string` | Não | Observações impressas na nota fiscal ou anotações do registro. |
| `in.Taxes.RetainISS` | `bool` | Sim | Indica se o ISS é retido na fonte pelo tomador do serviço. |
| `in.Taxes.ISS` | `Decimal` | Sim | Percentual do Imposto Sobre Serviços aplicado pela prefeitura. |
| `in.Taxes.COFINS` | `Decimal` | Sim | Percentual da Contribuição para Financiamento da Seguridade Social na nota fiscal. |
| `in.Taxes.CSLL` | `Decimal` | Sim | Percentual da Contribuição Social sobre o Lucro Líquido retido na nota. |
| `in.Taxes.INSS` | `Decimal` | Sim | Percentual da contribuição previdenciária retida na nota fiscal. |
| `in.Taxes.IR` | `Decimal` | Sim | Alíquota percentual de retenção de Imposto de Renda (IR). |
| `in.Taxes.PIS` | `Decimal` | Sim | Percentual do Programa de Integração Social aplicado na nota fiscal. |
| `in.Taxes.NBSCode` | `*string` | Não | Código da Nomenclatura Brasileira de Serviços (NBS). |
| `in.Taxes.FederalServiceTaxCode` | `*string` | Não | Código opcional de tributação nacional do serviço. |
| `in.Taxes.OperationCofins` | `*Decimal` | Não | Alíquota percentual de COFINS específica da operação. |
| `in.Taxes.OperationIndicatorCode` | `*string` | Não | Código indicador da operação fiscal. |
| `in.Taxes.OperationPis` | `*Decimal` | Não | Alíquota percentual de PIS específica da operação. |
| `in.Taxes.OperationTypeCode` | `*int` | Não | Código numérico do tipo de operação fiscal. |
| `in.Taxes.PisCofinsRetentionType` | `*string` | Não | Código do tipo de retenção de PIS/COFINS. |
| `in.Taxes.PisCofinsTaxStatus` | `*string` | Não | Código de situação tributária (CST) de PIS/COFINS. |
| `in.Taxes.RealEstateInfo.CIBCode` | `*string` | Não | Código do Cadastro Imobiliário Brasileiro (CIB) para serviços imobiliários. |
| `in.Taxes.RealEstateInfo.FiscalPropertyRegistration` | `*string` | Não | Inscrição imobiliária municipal para serviços ligados a imóveis. |
| `in.Taxes.RealEstateInfo.Address` | `*string` | Não | Nome da rua, avenida ou logradouro do endereço. |
| `in.Taxes.RealEstateInfo.AddressNumber` | `*string` | Não | Número do imóvel no endereço. |
| `in.Taxes.RealEstateInfo.Complement` | `*string` | Não | Informação adicional do endereço, como apartamento, sala, conjunto ou bloco. |
| `in.Taxes.RealEstateInfo.Province` | `*string` | Não | Bairro ou distrito do endereço. |
| `in.Taxes.RealEstateInfo.PostalCode` | `*string` | Não | CEP do endereço, só com números. |
| `in.Taxes.RealEstateInfo.City` | `*int64` | Não | Código numérico interno da cidade no Asaas (ou objeto completo da cidade). |
| `in.Taxes.TaxClassificationCode` | `*string` | Não | Código de classificação tributária da reforma tributária. |
| `in.Taxes.TaxSituationCode` | `*string` | Não | Filtra classificações tributárias pelo código da situação tributária. |

**Retorno:** `(SubscriptionInvoiceSettings, *Response, error)`. Retorna a configuração atualizada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `MunicipalServiceID` | `string` | Identificador interno do serviço municipal no catálogo do Asaas. |
| `MunicipalServiceCode` | `string` | Código do serviço municipal conforme tabela da prefeitura. |
| `MunicipalServiceName` | `string` | Descrição do serviço municipal escolhida na nota fiscal (obrigatório). |
| `Deductions` | `*Money` | Valor de deduções fiscais em reais na nota fiscal. |
| `EffectiveDatePeriod` | `string` | Momento em que a nota fiscal da assinatura é emitida (por exemplo, na confirmação do pagamento ou antes do vencimento). |
| `InvoiceCreationPeriod` | `string` | Momento configurado para emissão automática das notas fiscais da assinatura. |
| `DaysBeforeDueDate` | `*int` | Quantos dias antes do vencimento a nota fiscal automática deve ser emitida. |
| `ReceivedOnly` | `*bool` | Quando true, só emite a nota fiscal depois que a cobrança for paga. |
| `Observations` | `*string` | Observações impressas na nota fiscal ou anotações do registro. |
| `UpdatePayment` | `*bool` | Quando true, atualiza o valor da cobrança vinculada para refletir retenções da nota fiscal. |
| `Taxes` | `*SubscriptionInvoiceTaxes` | Alíquotas e regras de impostos da nota fiscal. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound ou ErrBadRequest, confira o código da assinatura e os campos.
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
cfg, _, err := client.Subscriptions.UpdateInvoiceSettings(ctx, "sub_000001234567", asaas.SubscriptionInvoiceSettingsUpdate{
	EffectiveDatePeriod: "ON_PAYMENT_DUE_DATE",
})
if err != nil {
	return err
}
fmt.Println(cfg.EffectiveDatePeriod)
```

