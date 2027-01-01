# Invoices (Asaas SDK para Go)

Agendamento, consulta, alteração, emissão imediata e cancelamento de notas fiscais de serviço (NFSe).

### Invoices.All

Percorre automaticamente todas as notas fiscais que atendem aos filtros.

**Quando usar:** Para exportar todas as notas fiscais de um período para a contabilidade.

**Rota da API:** `GET /v3/invoices`

```go
func (s *InvoicesService) All(ctx context.Context, opts InvoiceListOptions) iter.Seq2[Invoice, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.EffectiveDateFrom` | `Date` | Não | Data inicial de emissão da nota fiscal para filtro (AAAA-MM-DD, inclusive). |
| `opts.EffectiveDateTo` | `Date` | Não | Data final de emissão da nota fiscal para filtro (AAAA-MM-DD, inclusive). |
| `opts.Payment` | `string` | Não | Código da cobrança vinculada (ou agrupador de taxas de recebimento). |
| `opts.Installment` | `string` | Não | Código do parcelamento vinculado (ou configuração de parcelamento no checkout). |
| `opts.ExternalReference` | `string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `opts.Status` | `InvoiceStatus` | Não | Situação atual do registro no seu ciclo de vida. |
| `opts.Customer` | `string` | Não | Código único do cliente no Asaas (por exemplo, cus_000005401844). |

**Retorno:** `iter.Seq2[Invoice, error]`. Retorna um iterador Go (iter.Seq2) sobre as notas fiscais.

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
for item, err := range client.Invoices.All(ctx, asaas.InvoiceListOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Invoices.Authorize

Emite imediatamente na prefeitura uma nota fiscal que estava agendada. Atenção: envia o documento fiscal oficial à prefeitura, pode notificar o cliente final e o cancelamento posterior depende das regras da prefeitura. Nunca é repetida automaticamente.

**Quando usar:** Para transmitir imediatamente à prefeitura uma nota fiscal agendada sem esperar a data programada.

**Rota da API:** `POST /v3/invoices/{id}/authorize`

```go
func (s *InvoicesService) Authorize(ctx context.Context, id string) (Invoice, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da nota fiscal agendada a emitir agora. |

**Retorno:** `(Invoice, *Response, error)`. Retorna a nota fiscal atualizada após o envio para autorização.

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, verifique com Get se a nota está agendada e sem pendências fiscais.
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
res, _, err := client.Invoices.Authorize(ctx, "inv_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Invoices.Cancel

Solicita o cancelamento de uma nota fiscal na prefeitura (ou apenas no Asaas quando CancelOnlyOnAsaas for true). Atenção: o cancelamento na prefeitura não pode ser desfeito. Nunca é repetida automaticamente.

**Quando usar:** Para cancelar uma nota fiscal na prefeitura ou apenas encerrar o registro no Asaas.

**Rota da API:** `POST /v3/invoices/{id}/cancel`

```go
func (s *InvoicesService) Cancel(ctx context.Context, id string, in InvoiceCancelRequest) (Invoice, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da nota fiscal a cancelar. |
| `in.CancelOnlyOnAsaas` | `*bool` | Não | Quando true, cancela a nota apenas no cadastro do Asaas sem enviar cancelamento à prefeitura. |

**Retorno:** `(Invoice, *Response, error)`. Retorna a nota fiscal atualizada com status de cancelamento.

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira se a prefeitura ainda permite cancelar a nota neste prazo.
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
soAsaas := false
inv, _, err := client.Invoices.Cancel(ctx, "inv_000001234567", asaas.InvoiceCancelRequest{
	CancelOnlyOnAsaas: &soAsaas,
})
if err != nil {
	return err
}
fmt.Println(inv.ID, inv.Status)
```

### Invoices.Create

Agenda uma nova nota fiscal de serviço vinculada a uma cobrança, parcelamento ou cliente. Atenção: na data programada ela será enviada à prefeitura e pode ser encaminhada ao cliente final. Nunca é repetida automaticamente.

**Quando usar:** Para agendar a emissão de uma nota fiscal de serviço vinculada a uma venda ou cliente.

**Rota da API:** `POST /v3/invoices`

```go
func (s *InvoicesService) Create(ctx context.Context, in InvoiceCreate) (Invoice, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Payment` | `*string` | Não | Código da cobrança vinculada (ou agrupador de taxas de recebimento). |
| `in.Installment` | `*string` | Não | Código do parcelamento vinculado (ou configuração de parcelamento no checkout). |
| `in.Customer` | `*string` | Não | Código único do cliente no Asaas (por exemplo, cus_000005401844). |
| `in.ServiceDescription` | `string` | Sim | Descrição detalhada do serviço prestado impressa na nota fiscal (obrigatório). |
| `in.Observations` | `string` | Sim | Observações impressas na nota fiscal ou anotações do registro. |
| `in.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Value` | `Money` | Sim | Valor em reais da operação (ou código da opção selecionada). |
| `in.Deductions` | `Money` | Sim | Valor de deduções fiscais em reais na nota fiscal. |
| `in.EffectiveDate` | `Date` | Sim | Data (ou data e hora) em que a operação foi efetivada ou programada para emissão. |
| `in.MunicipalServiceID` | `*string` | Não | Identificador interno do serviço municipal no catálogo do Asaas. |
| `in.MunicipalServiceCode` | `*string` | Não | Código do serviço municipal conforme tabela da prefeitura. |
| `in.MunicipalServiceName` | `string` | Sim | Descrição do serviço municipal escolhida na nota fiscal (obrigatório). |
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
| `in.Taxes.ReferencedInvoiceAccessKeyList` | `[]string` | Não | Chaves de acesso de notas fiscais referenciadas. |

**Retorno:** `(Invoice, *Response, error)`. Retorna a nota fiscal agendada.

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira se a conta tem FiscalInfo configurado e se serviço municipal e impostos são válidos.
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
valor, _ := asaas.ParseMoney("500.00", asaas.BRL)
ded, _ := asaas.ParseMoney("0.00", asaas.BRL)
emissao, _ := asaas.ParseDate("2027-02-15")
payID := "pay_080225913252"
inv, _, err := client.Invoices.Create(ctx, asaas.InvoiceCreate{
	Payment:              &payID,
	ServiceDescription:   "Consultoria de software",
	Observations:         "Referente ao mes 02/2027",
	Value:                valor,
	Deductions:           ded,
	EffectiveDate:        emissao,
	MunicipalServiceName: "Analise e desenvolvimento de sistemas",
})
if err != nil {
	return err
}
fmt.Println(inv.ID, inv.Status)
```

### Invoices.Get

Consulta os detalhes de uma nota fiscal pelo código dela, incluindo status, número, PDF e XML.

**Quando usar:** Para consultar status, número oficial e links de PDF e XML de uma nota fiscal.

**Rota da API:** `GET /v3/invoices/{id}`

```go
func (s *InvoicesService) Get(ctx context.Context, id string) (Invoice, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único da nota fiscal no Asaas. |

**Retorno:** `(Invoice, *Response, error)`. Retorna todos os dados da nota fiscal.

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da nota fiscal.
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
res, _, err := client.Invoices.Get(ctx, "inv_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Invoices.List

Lista em páginas as notas fiscais da conta com filtros por período, cobrança, parcelamento, cliente ou status.

**Quando usar:** Para listar notas fiscais em páginas filtrando por período, cliente, cobrança ou status.

**Rota da API:** `GET /v3/invoices`

```go
func (s *InvoicesService) List(ctx context.Context, opts InvoiceListOptions) (Page[Invoice], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.EffectiveDateFrom` | `Date` | Não | Data inicial de emissão da nota fiscal para filtro (AAAA-MM-DD, inclusive). |
| `opts.EffectiveDateTo` | `Date` | Não | Data final de emissão da nota fiscal para filtro (AAAA-MM-DD, inclusive). |
| `opts.Payment` | `string` | Não | Código da cobrança vinculada (ou agrupador de taxas de recebimento). |
| `opts.Installment` | `string` | Não | Código do parcelamento vinculado (ou configuração de parcelamento no checkout). |
| `opts.ExternalReference` | `string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `opts.Status` | `InvoiceStatus` | Não | Situação atual do registro no seu ciclo de vida. |
| `opts.Customer` | `string` | Não | Código único do cliente no Asaas (por exemplo, cus_000005401844). |

**Retorno:** `(Page[Invoice], *Response, error)`. Retorna uma página de notas fiscais.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise filtros e formato das datas.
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
page, _, err := client.Invoices.List(ctx, asaas.InvoiceListOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

### Invoices.Update

Altera os dados de uma nota fiscal ainda agendada (antes da emissão na prefeitura). Nunca é repetida automaticamente.

**Quando usar:** Para corrigir descrição, valor, data ou impostos de uma nota fiscal enquanto ainda está agendada.

**Rota da API:** `PUT /v3/invoices/{id}`

```go
func (s *InvoicesService) Update(ctx context.Context, id string, in InvoiceUpdate) (Invoice, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da nota fiscal agendada. |
| `in.ServiceDescription` | `*string` | Não | Descrição detalhada do serviço prestado impressa na nota fiscal (obrigatório). |
| `in.Observations` | `*string` | Não | Observações impressas na nota fiscal ou anotações do registro. |
| `in.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Value` | `*Money` | Não | Valor em reais da operação (ou código da opção selecionada). |
| `in.Deductions` | `*Money` | Não | Valor de deduções fiscais em reais na nota fiscal. |
| `in.EffectiveDate` | `*Date` | Não | Data (ou data e hora) em que a operação foi efetivada ou programada para emissão. |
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
| `in.Taxes.ReferencedInvoiceAccessKeyList` | `[]string` | Não | Chaves de acesso de notas fiscais referenciadas. |

**Retorno:** `(Invoice, *Response, error)`. Retorna a nota fiscal atualizada.

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, verifique com Get se a nota ainda está com status SCHEDULED.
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
obs := "Observacao atualizada"
inv, _, err := client.Invoices.Update(ctx, "inv_000001234567", asaas.InvoiceUpdate{
	Observations: &obs,
})
if err != nil {
	return err
}
fmt.Println(inv.ID, inv.Status)
```

