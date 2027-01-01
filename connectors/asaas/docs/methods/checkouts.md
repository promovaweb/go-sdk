# Checkouts (Asaas SDK para Go)

Criação e cancelamento de sessões de checkout hospedado no Asaas.

### Checkouts.Cancel

Cancela uma sessão de checkout ainda ativa para impedir novos pagamentos nela. Nunca é repetida automaticamente.

**Quando usar:** Quando o pedido foi cancelado no seu sistema e a sessão de checkout aberta não deve mais aceitar pagamento.

**Rota da API:** `POST /v3/checkouts/{id}/cancel`

```go
func (s *CheckoutsService) Cancel(ctx context.Context, id string) (CheckoutSession, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da sessão de checkout a cancelar. |

**Retorno:** `(CheckoutSession, *Response, error)`. Retorna a sessão atualizada com status cancelado.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `Link` | `string` | Endereço público (URL) da sessão de checkout para enviar ao comprador. |
| `Status` | `CheckoutStatus` | Situação atual do registro no seu ciclo de vida. |
| `MinutesToExpire` | `*int` | Tempo de validade da sessão de checkout em minutos. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `BillingTypes` | `[]BillingType` | Lista de meios de pagamento permitidos na sessão de checkout. |
| `ChargeTypes` | `[]ChargeType` | Lista de tipos de cobrança permitidos no checkout. |
| `Callback` | `*CheckoutCallback` | URLs de redirecionamento do cliente após o pagamento. |
| `Items` | `[]CheckoutItem` | Lista de produtos ou serviços incluídos na sessão de checkout. |
| `Subscription` | `*CheckoutSubscription` | Código ou configuração de assinatura recorrente vinculada. |
| `Installment` | `*CheckoutInstallment` | Código do parcelamento vinculado (ou configuração de parcelamento no checkout). |
| `Split` | `[]CheckoutSplit` | Lista de regras de divisão (split) configuradas no recurso. |
| `CustomerData` | `*CheckoutCustomerData` | Dados pré-preenchidos do comprador para agilizar o preenchimento no checkout. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound ou ErrBadRequest, verifique se a sessão já expirou ou foi paga.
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
res, _, err := client.Checkouts.Cancel(ctx, "chk_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Checkouts.Create

Cria uma nova sessão de checkout hospedado com itens, formas de pagamento aceitas e URLs de retorno. Nunca é repetida automaticamente.

**Quando usar:** Quando quiser gerar uma página hospedada no Asaas com carrinho de itens e redirecionamento de volta ao seu site.

**Rota da API:** `POST /v3/checkouts`

```go
func (s *CheckoutsService) Create(ctx context.Context, in CheckoutSessionCreate) (CheckoutSession, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.BillingTypes` | `[]BillingType` | Sim | Lista de meios de pagamento permitidos na sessão de checkout. |
| `in.ChargeTypes` | `[]ChargeType` | Sim | Lista de tipos de cobrança permitidos no checkout. |
| `in.MinutesToExpire` | `*int` | Não | Tempo de validade da sessão de checkout em minutos. |
| `in.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Callback.SuccessURL` | `string` | Sim | Endereço do seu site para onde o comprador vai após concluir o pagamento (obrigatório). |
| `in.Callback.CancelURL` | `string` | Sim | Endereço do seu site para onde o comprador é levado se cancelar o checkout (obrigatório). |
| `in.Callback.ExpiredURL` | `*string` | Não | Endereço opcional para onde o comprador vai se a sessão de checkout expirar. |
| `in.Items.Name` | `string` | Sim | Nome identificador do item, produto, link, webhook ou titular. |
| `in.Items.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.Items.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Items.Quantity` | `int` | Sim | Quantidade de unidades do item ou parcelas recorrentes. |
| `in.Items.Value` | `Money` | Sim | Valor em reais da operação (ou código da opção selecionada). |
| `in.Items.ImageBase64` | `string` | Sim | Imagem do produto em base64 exigida no item do checkout. |
| `in.CustomerData.Name` | `*string` | Não | Nome identificador do item, produto, link, webhook ou titular. |
| `in.CustomerData.CPFCNPJ` | `*string` | Não | CPF ou CNPJ, só com números. |
| `in.CustomerData.Email` | `*string` | Não | Endereço de e-mail principal. |
| `in.CustomerData.Phone` | `*string` | Não | Telefone fixo com DDD, só com números. |
| `in.CustomerData.Address` | `*string` | Não | Nome da rua, avenida ou logradouro do endereço. |
| `in.CustomerData.AddressNumber` | `*int` | Não | Número do imóvel no endereço. |
| `in.CustomerData.Complement` | `*string` | Não | Informação adicional do endereço, como apartamento, sala, conjunto ou bloco. |
| `in.CustomerData.Province` | `*string` | Não | Bairro ou distrito do endereço. |
| `in.CustomerData.PostalCode` | `*string` | Não | CEP do endereço, só com números. |
| `in.CustomerData.City` | `*int` | Não | Código numérico interno da cidade no Asaas (ou objeto completo da cidade). |
| `in.Subscription.Cycle` | `SubscriptionCycle` | Sim | Periodicidade de cobrança recorrente (semanal, mensal, trimestral, anual, etc.). |
| `in.Subscription.NextDueDate` | `*Date` | Não | Data do próximo vencimento no formato AAAA-MM-DD. |
| `in.Subscription.EndDate` | `*Date` | Não | Data final opcional da recorrência ou validade (AAAA-MM-DD). |
| `in.Installment.MaxInstallmentCount` | `int` | Sim | Número máximo de parcelas oferecidas ao comprador. |
| `in.Splits.WalletID` | `string` | Sim | Código único da carteira Asaas usada em splits e transferências internas. |
| `in.Splits.FixedValue` | `*Money` | Não | Valor fixo em reais destinado ao repasse (split). |
| `in.Splits.PercentageValue` | `*Decimal` | Não | Percentual destinado ao repasse (split) no checkout. |
| `in.Splits.TotalFixedValue` | `*Money` | Não | Valor fixo total em reais dividido entre todas as parcelas. |

**Retorno:** `(CheckoutSession, *Response, error)`. Retorna a sessão de checkout criada com o link (URL) para direcionar o comprador.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Código único do registro no Asaas. |
| `Link` | `string` | Endereço público (URL) da sessão de checkout para enviar ao comprador. |
| `Status` | `CheckoutStatus` | Situação atual do registro no seu ciclo de vida. |
| `MinutesToExpire` | `*int` | Tempo de validade da sessão de checkout em minutos. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `BillingTypes` | `[]BillingType` | Lista de meios de pagamento permitidos na sessão de checkout. |
| `ChargeTypes` | `[]ChargeType` | Lista de tipos de cobrança permitidos no checkout. |
| `Callback` | `*CheckoutCallback` | URLs de redirecionamento do cliente após o pagamento. |
| `Items` | `[]CheckoutItem` | Lista de produtos ou serviços incluídos na sessão de checkout. |
| `Subscription` | `*CheckoutSubscription` | Código ou configuração de assinatura recorrente vinculada. |
| `Installment` | `*CheckoutInstallment` | Código do parcelamento vinculado (ou configuração de parcelamento no checkout). |
| `Split` | `[]CheckoutSplit` | Lista de regras de divisão (split) configuradas no recurso. |
| `CustomerData` | `*CheckoutCustomerData` | Dados pré-preenchidos do comprador para agilizar o preenchimento no checkout. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira itens, valores, formas de pagamento e URLs de callback.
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
valor, _ := asaas.ParseMoney("299.00", asaas.BRL)
sessao, _, err := client.Checkouts.Create(ctx, asaas.CheckoutSessionCreate{
	BillingTypes: []asaas.BillingType{asaas.BillingTypePix},
	ChargeTypes:  []asaas.ChargeType{asaas.ChargeTypeDetached},
	Callback: asaas.CheckoutCallback{
		SuccessURL: "https://example.com/obrigado",
		CancelURL:  "https://example.com/cancelado",
	},
	Items: []asaas.CheckoutItem{{Name: "Curso Go", Quantity: 1, Value: valor}},
})
if err != nil {
	return err
}
fmt.Println(sessao.Link)
```

