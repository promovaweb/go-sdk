# MyEduzz (Eduzz SDK para Go)

MyEduzz é o painel comercial e financeiro da Eduzz; este serviço reúne vendas, assinaturas, clientes, produtos, ofertas, cupons, afiliados, chargebacks, notas fiscais, extrato financeiro e transferências.

### MyEduzz.AddAdditionalCharge

Lança uma cobrança avulsa extra em uma assinatura existente no MyEduzz. Atenção: movimenta dinheiro, pode avisar o cliente final e não pode ser desfeita automaticamente. Nunca repete em falha.

**Quando usar:** Use para cobrar um valor pontual adicional (como upgrade ou serviço extra) vinculado à assinatura.

**Rota da API:** `POST /myeduzz/v1/subscriptions/additional-charges`

```go
func (s *MyEduzzService) AddAdditionalCharge(ctx context.Context, in AdditionalChargeInput) (AdditionalCharge, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.SubscriptionID` | `string` | Sim | Identificador da assinatura que receberá a cobrança extra. |
| `in.OriginKey` | `string` | Sim | Chave única gerada no seu sistema para rastrear a origem da cobrança. |
| `in.ReferenceDate` | `string` | Sim | Data de referência para inclusão da cobrança na fatura. |
| `in.PaymentStatusCallbackURL` | `string` | Sim | Endereço HTTPS que receberá avisos de mudança de status do pagamento. |
| `in.ContentID` | `string` | Sim | Identificador do produto ou conteúdo associado à cobrança adicional. |
| `in.Price.Currency` | `string` | Sim | Código ISO 4217 da moeda (por exemplo, BRL ou USD). |
| `in.Price.Value` | `Decimal` | Sim | Valor monetário em Decimal exato, sem arredondamento de ponto flutuante. |
| `in.Description` | `string` | Sim | Descrição exibida na fatura do assinante. |

**Retorno:** `(AdditionalCharge, *Response, error)`. Devolve o registro da cobrança adicional criada (AdditionalCharge) com ID e status, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador da cobrança adicional criada. |
| `OriginKey` | `string` | Chave de origem enviada pelo seu sistema para rastrear a cobrança. |
| `SubscriptionID` | `string` | Identificador da assinatura à qual a cobrança foi vinculada. |
| `Status` | `string` | Situação atual da cobrança adicional. |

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
chg, _, err := client.MyEduzz.AddAdditionalCharge(ctx, eduzz.AdditionalChargeInput{
	SubscriptionID: "sub-123",
	OriginKey:      "orig-001",
	ReferenceDate:  "2026-06-01",
	ContentID:      "prod-123",
	Price:          eduzz.Money{Value: eduzz.Decimal("49.90"), Currency: "BRL"},
	Description:    "Mentoria extra",
})
if err != nil {
	return err
}
fmt.Println(chg.ID, chg.Status)
```

### MyEduzz.AffiliateFiscalDocumentsIter

Percorre automaticamente todas as páginas de documentos fiscais de afiliados no MyEduzz.

**Quando usar:** Use para processar em lote todas as notas fiscais de afiliados de um período.

**Rota da API:** Iterador local que chama MyEduzz.ListAffiliateFiscalDocuments página a página até o fim.

```go
func (s *MyEduzzService) AffiliateFiscalDocumentsIter(ctx context.Context, opts ListFiscalDocumentsOptions) iter.Seq2[FiscalDocument, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período de emissão. |
| `opts.EndDate` | `time.Time` | Não | Data final do período de emissão. |
| `opts.Status` | `FiscalDocumentStatus` | Não | Filtra pela situação do documento fiscal. |
| `opts.Name` | `string` | Não | Filtra pelo nome do destinatário. |
| `opts.Email` | `string` | Não | Filtra pelo e-mail do destinatário do documento fiscal. |
| `opts.SaleID` | `string` | Não | Filtra pelo identificador da venda associada. |
| `opts.ProductID` | `string` | Não | Filtra pelo identificador do produto. |
| `opts.DocumentID` | `string` | Não | Filtra pelo identificador do documento fiscal. |

**Retorno:** `iter.Seq2[FiscalDocument, error]`. Devolve um iterador Go (iter.Seq2) que entrega um documento fiscal de afiliado por vez.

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
for doc, err := range client.MyEduzz.AffiliateFiscalDocumentsIter(ctx, eduzz.ListFiscalDocumentsOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(doc.Document)
}
```

### MyEduzz.AffiliatesIter

Percorre automaticamente todas as páginas de afiliados do MyEduzz.

**Quando usar:** Use para sincronizar toda a base de afiliados sem controlar páginas manualmente.

**Rota da API:** Iterador local que chama MyEduzz.ListAffiliates página a página até o fim.

```go
func (s *MyEduzzService) AffiliatesIter(ctx context.Context, opts ListAffiliatesOptions) iter.Seq2[Affiliate, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.ProductIDs` | `[]string` | Não | Lista de identificadores de produtos para restringir os afiliados retornados. |

**Retorno:** `iter.Seq2[Affiliate, error]`. Devolve um iterador Go (iter.Seq2) que entrega um afiliado por vez.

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
for af, err := range client.MyEduzz.AffiliatesIter(ctx, eduzz.ListAffiliatesOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(af.ID)
}
```

### MyEduzz.BulkCancelSubscriptions

Cancela várias assinaturas em lote no MyEduzz. Atenção: interrompe cobranças recorrentes, pode avisar os assinantes e nunca repete automaticamente.

**Quando usar:** Use para encerrar um grupo de contratos em uma única chamada informando o motivo.

**Rota da API:** `POST /myeduzz/v1/subscriptions/bulk-cancel`

```go
func (s *MyEduzzService) BulkCancelSubscriptions(ctx context.Context, in BulkCancelSubscriptionsInput) (BulkCancelResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `in.Subscriptions` | `[]string` | Sim | Lista com os identificadores das assinaturas a cancelar. |
| `in.CancelReason` | `string` | Não | Motivo registrado para o cancelamento das assinaturas. |

**Retorno:** `(BulkCancelResult, *Response, error)`. Devolve o resultado consolidado por assinatura (BulkCancelResult) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Message` | `string` | Resumo geral devolvido pela API sobre o processamento do lote. |
| `Results` | `[]BulkCancelItemResult` | Lista com o resultado individual de cada assinatura enviada. |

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
res, _, err := client.MyEduzz.BulkCancelSubscriptions(ctx, eduzz.BulkCancelSubscriptionsInput{
	Subscriptions: []string{"sub-123"},
	CancelReason:  "Solicitacao do cliente",
})
if err != nil {
	return err
}
fmt.Println(res.Message, len(res.Results))
```

### MyEduzz.BuyerFiscalDocumentsIter

Percorre automaticamente todas as páginas de documentos fiscais de compradores no MyEduzz.

**Quando usar:** Use em rotinas de sincronização fiscal para processar todos os documentos do período.

**Rota da API:** Iterador local que chama MyEduzz.ListBuyerFiscalDocuments página a página até o fim.

```go
func (s *MyEduzzService) BuyerFiscalDocumentsIter(ctx context.Context, opts ListFiscalDocumentsOptions) iter.Seq2[FiscalDocument, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período de emissão. |
| `opts.EndDate` | `time.Time` | Não | Data final do período de emissão. |
| `opts.Status` | `FiscalDocumentStatus` | Não | Filtra pela situação do documento fiscal. |
| `opts.Name` | `string` | Não | Filtra pelo nome do destinatário. |
| `opts.Email` | `string` | Não | Filtra pelo e-mail do destinatário do documento fiscal. |
| `opts.SaleID` | `string` | Não | Filtra pelo identificador da venda associada. |
| `opts.ProductID` | `string` | Não | Filtra pelo identificador do produto. |
| `opts.DocumentID` | `string` | Não | Filtra pelo identificador do documento fiscal. |

**Retorno:** `iter.Seq2[FiscalDocument, error]`. Devolve um iterador Go (iter.Seq2) que entrega um documento fiscal por vez.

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
for doc, err := range client.MyEduzz.BuyerFiscalDocumentsIter(ctx, eduzz.ListFiscalDocumentsOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(doc.Document)
}
```

### MyEduzz.ChangeAffiliateFiscalDocumentStatus

Altera o status de um documento fiscal de afiliado no MyEduzz. Não repete automaticamente em falha.

**Quando usar:** Use para aprovar, cancelar ou atualizar a situação fiscal da nota enviada por um afiliado.

**Rota da API:** `PATCH /myeduzz/v1/financial/affiliate/fiscal-documents/{id}/change-status`

```go
func (s *MyEduzzService) ChangeAffiliateFiscalDocumentStatus(ctx context.Context, id string, in ChangeFiscalDocumentStatusInput) (FiscalDocumentStatusResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |
| `in.Status` | `FiscalDocumentStatus` | Sim | Situação fiscal desejada (como approved ou canceled). |

**Retorno:** `(FiscalDocumentStatusResult, *Response, error)`. Devolve a confirmação da atualização (FiscalDocumentStatusResult) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Updated` | `bool` | Indica se a Eduzz aplicou a mudança de status no documento fiscal. |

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
res, _, err := client.MyEduzz.ChangeAffiliateFiscalDocumentStatus(ctx, "fdoc-456", eduzz.ChangeFiscalDocumentStatusInput{
	Status: eduzz.FiscalDocumentStatusApproved,
})
if err != nil {
	return err
}
fmt.Println(res.Updated)
```

### MyEduzz.ChangeBuyerFiscalDocumentStatus

Altera o status de um documento fiscal de comprador no MyEduzz. Não repete automaticamente em falha.

**Quando usar:** Use após emitir ou cancelar a nota fiscal no seu sistema para refletir o status na Eduzz.

**Rota da API:** `PATCH /myeduzz/v1/financial/buyer/fiscal-documents/{id}/change-status`

```go
func (s *MyEduzzService) ChangeBuyerFiscalDocumentStatus(ctx context.Context, id string, in ChangeFiscalDocumentStatusInput) (FiscalDocumentStatusResult, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |
| `in.Status` | `FiscalDocumentStatus` | Sim | Situação fiscal desejada (como approved ou canceled). |

**Retorno:** `(FiscalDocumentStatusResult, *Response, error)`. Devolve a confirmação se o documento fiscal foi atualizado (FiscalDocumentStatusResult) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Updated` | `bool` | Indica se a Eduzz aplicou a mudança de status no documento fiscal. |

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
res, _, err := client.MyEduzz.ChangeBuyerFiscalDocumentStatus(ctx, "fdoc-123", eduzz.ChangeFiscalDocumentStatusInput{
	Status: eduzz.FiscalDocumentStatusApproved,
})
if err != nil {
	return err
}
fmt.Println(res.Updated)
```

### MyEduzz.ChangeRecurringDate

Altera o dia de cobrança recorrente de uma assinatura no MyEduzz. Atenção: modifica o calendário financeiro do cliente e nunca repete automaticamente.

**Quando usar:** Use quando o assinante pedir para mudar o dia de vencimento da mensalidade.

**Rota da API:** `PUT /myeduzz/v1/subscriptions/{id}/recurring-date`

```go
func (s *MyEduzzService) ChangeRecurringDate(ctx context.Context, id string, in ChangeRecurringDateInput) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |
| `in.DueDateDay` | `string` | Sim | Novo dia do mês para vencimento da cobrança recorrente. |
| `in.Motive` | `string` | Sim | Justificativa informada para a troca de data. |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.MyEduzz.ChangeRecurringDate(ctx, "sub-123", eduzz.ChangeRecurringDateInput{
	DueDateDay: "15",
	Motive:     "Preferencia do assinante",
})
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

### MyEduzz.ChargebacksIter

Percorre automaticamente todas as páginas de contestações de pagamento no MyEduzz.

**Quando usar:** Use para auditar todo o histórico de chargebacks sem controlar páginas manualmente.

**Rota da API:** Iterador local que chama MyEduzz.ListChargebacks página a página até o fim.

```go
func (s *MyEduzzService) ChargebacksIter(ctx context.Context, opts ListChargebacksOptions) iter.Seq2[ChargebackItem, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período de abertura da disputa. |
| `opts.EndDate` | `time.Time` | Não | Data final do período de abertura da disputa. |
| `opts.ID` | `int64` | Não | Filtra por identificador específico de chargeback. |
| `opts.ChargebackStatus` | `ChargebackStatus` | Não | Filtra pela situação atual da disputa. |
| `opts.BuyerEmail` | `string` | Não | Filtra pelo e-mail do comprador que contestou o pagamento. |

**Retorno:** `iter.Seq2[ChargebackItem, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma contestação por vez.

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
for cb, err := range client.MyEduzz.ChargebacksIter(ctx, eduzz.ListChargebacksOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(cb.ID, cb.Total.Value)
}
```

### MyEduzz.CustomersIter

Percorre automaticamente todas as páginas de clientes cadastrados no MyEduzz.

**Quando usar:** Use para sincronizar toda a base de clientes com seu CRM sem controlar páginas.

**Rota da API:** Iterador local que chama MyEduzz.ListCustomers página a página até o fim.

```go
func (s *MyEduzzService) CustomersIter(ctx context.Context, opts ListCustomersOptions) iter.Seq2[Customer, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Order` | `string` | Não | Critério de ordenação dos clientes. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período de cadastro ou compra. |
| `opts.EndDate` | `time.Time` | Não | Data final do período de cadastro ou compra. |

**Retorno:** `iter.Seq2[Customer, error]`. Devolve um iterador Go (iter.Seq2) que entrega um cliente por vez.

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
for cli, err := range client.MyEduzz.CustomersIter(ctx, eduzz.ListCustomersOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(cli.ID, cli.Email)
}
```

### MyEduzz.FinancialStatementIter

Percorre automaticamente todas as páginas do extrato financeiro do MyEduzz.

**Quando usar:** Use para exportar todo o extrato de um período para o sistema contábil.

**Rota da API:** Iterador local que chama MyEduzz.ListFinancialStatement página a página até o fim.

```go
func (s *MyEduzzService) FinancialStatementIter(ctx context.Context, opts ListFinancialStatementOptions) iter.Seq2[FinancialStatementEntry, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período do extrato. |
| `opts.EndDate` | `time.Time` | Não | Data final do período do extrato. |
| `opts.SaleID` | `int64` | Não | Filtra lançamentos vinculados a uma venda específica. |

**Retorno:** `iter.Seq2[FinancialStatementEntry, error]`. Devolve um iterador Go (iter.Seq2) que entrega um lançamento financeiro por vez.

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
for lanc, err := range client.MyEduzz.FinancialStatementIter(ctx, eduzz.ListFinancialStatementOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(lanc.ID)
}
```

### MyEduzz.GetCustomerByEmail

Busca o cadastro completo de um cliente pelo e-mail no MyEduzz.

**Quando usar:** Use no atendimento ou checkout para localizar endereço e histórico de compras de um comprador conhecido.

**Rota da API:** `GET /myeduzz/v1/customers/{email}`

```go
func (s *MyEduzzService) GetCustomerByEmail(ctx context.Context, email string) (Customer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `email` | `string` | Sim | formato: email | E-mail usado para localizar o cadastro. |

**Retorno:** `(Customer, *Response, error)`. Devolve o cadastro completo do cliente (Customer) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do cliente no MyEduzz. |
| `Name` | `string` | Nome completo do cliente. |
| `Email` | `string` | E-mail principal do cliente. |
| `Phone` | `MyEduzzPhone` | Telefone estruturado com DDI, DDD e número. |
| `Address` | `*CustomerAddress` | Endereço postal cadastrado do cliente. |
| `PurchaseHistoryOverview` | `*CustomerPurchaseHistory` | Resumo financeiro do histórico de compras do cliente. |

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
cli, _, err := client.MyEduzz.GetCustomerByEmail(ctx, "maria@example.com")
if err != nil {
	return err
}
fmt.Println(cli.ID, cli.Name)
```

### MyEduzz.GetProduct

Consulta os detalhes completos de um produto específico no MyEduzz.

**Quando usar:** Use quando já possui o identificador do produto e precisa ver preço, moderação e meios de pagamento.

**Rota da API:** `GET /myeduzz/v1/products/{id}`

```go
func (s *MyEduzzService) GetProduct(ctx context.Context, id string) (Product, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(Product, *Response, error)`. Devolve o produto completo (Product) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único do produto no MyEduzz. |
| `Name` | `string` | Nome comercial do produto. |
| `Description` | `string` | Descrição comercial do produto. |
| `ProducerID` | `string` | Identificador da conta produtora dona do produto. |
| `Type` | `string` | Tipo do produto (digital, físico, evento ou serviço). |
| `Status` | `string` | Situação comercial atual do produto. |
| `Author` | `string` | Nome do autor exibido para o produto. |
| `Moderation` | `string` | Estado da revisão e moderação da Eduzz sobre o produto. |
| `CreatedAt` | `string` | Data e hora de cadastro do produto. |
| `UpdatedAt` | `string` | Data e hora da última alteração do produto. |
| `Payment` | `ProductPayment` | Configuração de preço, cobrança e meios de pagamento aceitos. |
| `ImageURL` | `string` | Endereço da imagem de capa do produto. |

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
prod, _, err := client.MyEduzz.GetProduct(ctx, "prod-123")
if err != nil {
	return err
}
fmt.Println(prod.Name, prod.Status)
```

### MyEduzz.GetSale

Consulta os detalhes completos de uma venda específica no MyEduzz.

**Quando usar:** Use quando já possui o identificador da fatura ou venda e quer ver valores, taxas, itens e reembolso.

**Rota da API:** `GET /myeduzz/v1/sales/{id}`

```go
func (s *MyEduzzService) GetSale(ctx context.Context, id string) (Sale, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(Sale, *Response, error)`. Devolve todos os dados da venda (Sale) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da venda ou fatura. |
| `ContractID` | `string` | Identificador do contrato de assinatura, quando a venda for recorrente. |
| `Status` | `SaleStatus` | Situação financeira atual da venda. |
| `GrossGain` | `Money` | Valor bruto da venda antes de taxas e divisões. |
| `NetGain` | `Money` | Valor líquido creditado ao produtor após taxas e comissões. |
| `PartnersGain` | `Money` | Valor total destinado a coprodutores e parceiros. |
| `AffiliatesGain` | `Money` | Valor total destinado a comissões de afiliados. |
| `Fee` | `*Money` | Taxa cobrada pela plataforma Eduzz. |
| `Total` | `Money` | Valor total pago pelo comprador. |
| `TotalInterest` | `Money` | Total de juros de parcelamento pagos na venda. |
| `Installments` | `int` | Quantidade de parcelas escolhida pelo comprador. |
| `AlumyFee` | `*Money` | Taxa adicional do Alumy, quando aplicável. |
| `InstallmentSettlementFee` | `*Money` | Taxa de antecipação ou liquidação de parcelamento. |
| `Others` | `Money` | Outros ajustes financeiros aplicados à venda. |
| `Currency` | `string` | Código ISO 4217 da moeda da venda. |
| `Locale` | `string` | Idioma ou região do checkout da venda. |
| `DueDate` | `string` | Data de vencimento da fatura. |
| `PaidAt` | `string` | Data e hora de confirmação do pagamento. |
| `CreditDate` | `string` | Data prevista ou efetiva de liberação do saldo. |
| `IsInfiniteFunnel` | `bool` | Indica se a venda foi gerada pelo Funil Infinito. |
| `RecoveringStatus` | `string` | Situação de recuperação de cobrança, quando aplicável. |
| `Tracker` | `string` | Primeiro parâmetro personalizado de rastreamento (tracker). |
| `Tracker2` | `string` | Segundo parâmetro personalizado de rastreamento. |
| `Tracker3` | `string` | Terceiro parâmetro personalizado de rastreamento. |
| `CreatedAt` | `string` | Data e hora de criação da venda. |
| `UpdatedAt` | `string` | Data e hora da última atualização da venda. |
| `Payment` | `SalePayment` | Meio de pagamento, detalhe e link de boleto ou Pix. |
| `Product` | `SaleProduct` | Resumo do produto principal vendido. |
| `Refund` | `*SaleRefund` | Detalhes de solicitação ou efetivação de reembolso, quando houver. |
| `Affiliate` | `*SalePartyRef` | Identificação do afiliado principal da venda, quando houver. |
| `Recipient` | `SalePerson` | Dados do destinatário de entrega, quando diferente do comprador. |
| `Buyer` | `SalePerson` | Dados cadastrais e endereço do comprador. |
| `Producer` | `SalePartyRef` | Identificação do produtor da venda. |
| `Affiliates` | `[]SaleCommissionParty` | Lista completa de afiliados comissionados na venda. |
| `Partners` | `[]SaleCommissionParty` | Lista de coprodutores e parceiros comissionados na venda. |
| `Items` | `[]SaleLineItem` | Itens detalhados da venda, incluindo quantidade, desconto e frete. |
| `Offer` | `SaleOffer` | Oferta utilizada no checkout. |
| `UTM` | `*SaleUTM` | Parâmetros UTM capturados na origem da venda. |
| `OrderBump` | `SaleOrderBump` | Indica se a venda tem ou pertence a um Order Bump. |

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
venda, _, err := client.MyEduzz.GetSale(ctx, "sale-123")
if err != nil {
	return err
}
fmt.Println(venda.ID, venda.NetGain.Value)
```

### MyEduzz.GetSubscription

Consulta os detalhes completos de uma assinatura específica no MyEduzz.

**Quando usar:** Use quando já possui o identificador do contrato e quer ver parcelas, recorrência e cliente.

**Rota da API:** `GET /myeduzz/v1/subscriptions/{id}`

```go
func (s *MyEduzzService) GetSubscription(ctx context.Context, id string) (Subscription, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(Subscription, *Response, error)`. Devolve o contrato completo de assinatura (Subscription) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da assinatura. |
| `CreatedAt` | `string` | Data e hora de criação da assinatura. |
| `UpdatedAt` | `string` | Data e hora da última alteração da assinatura. |
| `Status` | `SubscriptionStatus` | Situação atual do contrato de assinatura. |
| `FirstInvoiceID` | `string` | Identificador da primeira fatura gerada na adesão. |
| `IsFinite` | `bool` | Indica se a assinatura tem número definido de ciclos. |
| `IsUnlimitedInstallments` | `bool` | Indica se a assinatura continua indefinidamente até ser cancelada. |
| `HasNegotiation` | `bool` | Indica se há negociação ativa de parcelas em atraso. |
| `Interruption` | `*SubscriptionInterruption` | Detalhes de cancelamento ou suspensão, quando interrompida. |
| `Recurrence` | `SubscriptionRecurrence` | Datas de início, vencimento atual, próximo vencimento e frequência. |
| `Charges` | `SubscriptionCharges` | Contadores de cobranças pagas, pendentes e negociadas. |
| `Products` | `[]SubscriptionProduct` | Produtos e entregas incluídos na assinatura. |
| `Payment` | `SubscriptionPayment` | Meio de pagamento, preço e parcelamento da assinatura. |
| `Client` | `SubscriptionClient` | Dados de contato do assinante. |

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
sub, _, err := client.MyEduzz.GetSubscription(ctx, "sub-123")
if err != nil {
	return err
}
fmt.Println(sub.ID, sub.Status)
```

### MyEduzz.GetSubscriptionCustomer

Consulta os dados do assinante e todas as assinaturas ligadas a um e-mail no MyEduzz.

**Quando usar:** Use no atendimento ao cliente para localizar rapidamente os contratos de um assinante pelo e-mail.

**Rota da API:** `GET /myeduzz/v1/subscriptions/customers/{email}`

```go
func (s *MyEduzzService) GetSubscriptionCustomer(ctx context.Context, email string) (SubscriptionCustomer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Detalhes | Descrição |
| --- | --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | - | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `email` | `string` | Sim | formato: email | E-mail usado para localizar o cadastro. |

**Retorno:** `(SubscriptionCustomer, *Response, error)`. Devolve os dados do cliente e a lista de assinaturas dele (SubscriptionCustomer), além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Name` | `string` | Nome completo do assinante. |
| `Email` | `string` | E-mail do assinante. |
| `Phone` | `MyEduzzPhone` | Telefone do assinante. |
| `Subscriptions` | `[]Subscription` | Lista de contratos de assinatura encontrados para este cliente. |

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
cli, _, err := client.MyEduzz.GetSubscriptionCustomer(ctx, "maria@example.com")
if err != nil {
	return err
}
fmt.Println(cli.Name, len(cli.Subscriptions))
```

### MyEduzz.ListAffiliateFiscalDocuments

Lista uma página de documentos fiscais de afiliados no MyEduzz.

**Quando usar:** Use para consultar notas fiscais de comissão enviadas ou pendentes de afiliados.

**Rota da API:** `GET /myeduzz/v1/financial/affiliate/fiscal-documents`

```go
func (s *MyEduzzService) ListAffiliateFiscalDocuments(ctx context.Context, opts ListFiscalDocumentsOptions) (Page[FiscalDocument], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período de emissão. |
| `opts.EndDate` | `time.Time` | Não | Data final do período de emissão. |
| `opts.Status` | `FiscalDocumentStatus` | Não | Filtra pela situação do documento fiscal. |
| `opts.Name` | `string` | Não | Filtra pelo nome do destinatário. |
| `opts.Email` | `string` | Não | Filtra pelo e-mail do destinatário do documento fiscal. |
| `opts.SaleID` | `string` | Não | Filtra pelo identificador da venda associada. |
| `opts.ProductID` | `string` | Não | Filtra pelo identificador do produto. |
| `opts.DocumentID` | `string` | Não | Filtra pelo identificador do documento fiscal. |

**Retorno:** `(Page[FiscalDocument], *Response, error)`. Devolve uma página de documentos fiscais de afiliados (Page[FiscalDocument]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListAffiliateFiscalDocuments(ctx, eduzz.ListFiscalDocumentsOptions{Status: eduzz.FiscalDocumentStatusPending})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListAffiliates

Lista uma página de afiliados da conta MyEduzz, podendo filtrar por produtos específicos.

**Quando usar:** Use para acompanhar a rede de afiliados vinculada aos seus produtos.

**Rota da API:** `GET /myeduzz/v1/affiliates`

```go
func (s *MyEduzzService) ListAffiliates(ctx context.Context, opts ListAffiliatesOptions) (Page[Affiliate], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.ProductIDs` | `[]string` | Não | Lista de identificadores de produtos para restringir os afiliados retornados. |

**Retorno:** `(Page[Affiliate], *Response, error)`. Devolve uma página de afiliados (Page[Affiliate]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListAffiliates(ctx, eduzz.ListAffiliatesOptions{ProductIDs: []string{"prod-123"}})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListBuyerFiscalDocuments

Lista uma página de documentos fiscais de compradores (notas fiscais de venda) no MyEduzz.

**Quando usar:** Use para integrar emissores de nota fiscal e consultar notas pendentes ou emitidas para compradores.

**Rota da API:** `GET /myeduzz/v1/financial/buyer/fiscal-documents`

```go
func (s *MyEduzzService) ListBuyerFiscalDocuments(ctx context.Context, opts ListFiscalDocumentsOptions) (Page[FiscalDocument], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período de emissão. |
| `opts.EndDate` | `time.Time` | Não | Data final do período de emissão. |
| `opts.Status` | `FiscalDocumentStatus` | Não | Filtra pela situação do documento fiscal. |
| `opts.Name` | `string` | Não | Filtra pelo nome do destinatário. |
| `opts.Email` | `string` | Não | Filtra pelo e-mail do destinatário do documento fiscal. |
| `opts.SaleID` | `string` | Não | Filtra pelo identificador da venda associada. |
| `opts.ProductID` | `string` | Não | Filtra pelo identificador do produto. |
| `opts.DocumentID` | `string` | Não | Filtra pelo identificador do documento fiscal. |

**Retorno:** `(Page[FiscalDocument], *Response, error)`. Devolve uma página de documentos fiscais (Page[FiscalDocument]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListBuyerFiscalDocuments(ctx, eduzz.ListFiscalDocumentsOptions{Status: eduzz.FiscalDocumentStatusPending})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListChargebacks

Lista uma página de contestações de pagamento (chargebacks) no MyEduzz.

**Quando usar:** Use para acompanhar disputas abertas, prazos de envio de defesa e resultados de chargebacks.

**Rota da API:** `GET /myeduzz/v1/sales/chargebacks`

```go
func (s *MyEduzzService) ListChargebacks(ctx context.Context, opts ListChargebacksOptions) (Page[ChargebackItem], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período de abertura da disputa. |
| `opts.EndDate` | `time.Time` | Não | Data final do período de abertura da disputa. |
| `opts.ID` | `int64` | Não | Filtra por identificador específico de chargeback. |
| `opts.ChargebackStatus` | `ChargebackStatus` | Não | Filtra pela situação atual da disputa. |
| `opts.BuyerEmail` | `string` | Não | Filtra pelo e-mail do comprador que contestou o pagamento. |

**Retorno:** `(Page[ChargebackItem], *Response, error)`. Devolve uma página de contestações (Page[ChargebackItem]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListChargebacks(ctx, eduzz.ListChargebacksOptions{ChargebackStatus: eduzz.ChargebackStatusNew})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListCustomers

Lista uma página de clientes cadastrados na conta MyEduzz com filtro por período.

**Quando usar:** Use para consultar a base de compradores, endereços e resumo de compras.

**Rota da API:** `GET /myeduzz/v1/customers`

```go
func (s *MyEduzzService) ListCustomers(ctx context.Context, opts ListCustomersOptions) (Page[Customer], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.Order` | `string` | Não | Critério de ordenação dos clientes. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período de cadastro ou compra. |
| `opts.EndDate` | `time.Time` | Não | Data final do período de cadastro ou compra. |

**Retorno:** `(Page[Customer], *Response, error)`. Devolve uma página de clientes (Page[Customer]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListCustomers(ctx, eduzz.ListCustomersOptions{})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListFinancialStatement

Lista uma página de lançamentos do extrato financeiro na API v2 do MyEduzz.

**Quando usar:** Use para conciliação bancária e conferência de entradas, saídas e taxas na conta Eduzz.

**Rota da API:** `GET /myeduzz/v2/financial/statement`

```go
func (s *MyEduzzService) ListFinancialStatement(ctx context.Context, opts ListFinancialStatementOptions) (Page[FinancialStatementEntry], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período do extrato. |
| `opts.EndDate` | `time.Time` | Não | Data final do período do extrato. |
| `opts.SaleID` | `int64` | Não | Filtra lançamentos vinculados a uma venda específica. |

**Retorno:** `(Page[FinancialStatementEntry], *Response, error)`. Devolve uma página de lançamentos do extrato (Page[FinancialStatementEntry]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListFinancialStatement(ctx, eduzz.ListFinancialStatementOptions{})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListProductCampaigns

Lista as campanhas de divulgação configuradas para um produto no MyEduzz.

**Quando usar:** Use para consultar links de campanha e comissionamento por clique do produto.

**Rota da API:** `GET /myeduzz/v1/products/{id}/campaigns`

```go
func (s *MyEduzzService) ListProductCampaigns(ctx context.Context, id string) ([]ProductCampaign, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `([]ProductCampaign, *Response, error)`. Devolve a lista de campanhas do produto (slice de ProductCampaign) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da campanha. |
| `Key` | `string` | Chave curta identificadora da campanha. |
| `Title` | `string` | Título da campanha de divulgação. |
| `URL` | `string` | Link de destino usado na campanha. |
| `ResultPerClick` | `CampaignClickResult` | Contagem de cliques atribuídos ao produtor e a afiliados. |
| `IsInfinityFunnel` | `bool` | Indica se a campanha participa do Funil Infinito da Eduzz. |
| `IsActive` | `bool` | Indica se a campanha está ativa. |
| `CreatedAt` | `string` | Data e hora de criação da campanha. |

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
camps, _, err := client.MyEduzz.ListProductCampaigns(ctx, "prod-123")
if err != nil {
	return err
}
fmt.Println(len(camps))
```

### MyEduzz.ListProductCoupons

Lista uma página de cupons de desconto cadastrados nos produtos do MyEduzz.

**Quando usar:** Use para consultar códigos promocionais ativos e regras de desconto.

**Rota da API:** `GET /myeduzz/v1/products/coupons`

```go
func (s *MyEduzzService) ListProductCoupons(ctx context.Context, opts PageOptions) (Page[ProductCoupon], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `(Page[ProductCoupon], *Response, error)`. Devolve uma página de cupons de produtos (Page[ProductCoupon]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListProductCoupons(ctx, eduzz.PageOptions{Page: 1, ItemsPerPage: 20})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListProductOffers

Lista as ofertas configuradas para um produto no MyEduzz, incluindo links de checkout e preços.

**Quando usar:** Use para obter os links de checkout de cada oferta e verificar qual é a oferta padrão.

**Rota da API:** `GET /myeduzz/v1/products/{id}/offers`

```go
func (s *MyEduzzService) ListProductOffers(ctx context.Context, id string) ([]ProductOffer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `([]ProductOffer, *Response, error)`. Devolve a lista de ofertas do produto (slice de ProductOffer) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da oferta. |
| `IsDefault` | `bool` | Indica se esta é a oferta principal do produto. |
| `Name` | `string` | Nome de exibição da oferta. |
| `IsVisibleToAffiliates` | `bool` | Indica se afiliados podem divulgar esta oferta. |
| `CheckoutURL` | `string` | Endereço público do checkout para esta oferta. |
| `DefaultPrice` | `Money` | Preço padrão configurado para a oferta. |
| `Prices` | `[]Money` | Tabela de preços adicionais ou por moeda da oferta. |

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
offers, _, err := client.MyEduzz.ListProductOffers(ctx, "prod-123")
if err != nil {
	return err
}
fmt.Println(len(offers))
```

### MyEduzz.ListProductPartners

Lista os coprodutores e parceiros vinculados a um produto no MyEduzz com comissões e permissões.

**Quando usar:** Use para auditar divisões de comissão e permissões de acesso de cada parceiro do produto.

**Rota da API:** `GET /myeduzz/v1/products/{id}/partners`

```go
func (s *MyEduzzService) ListProductPartners(ctx context.Context, id string) ([]ProductPartner, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `([]ProductPartner, *Response, error)`. Devolve a lista de parceiros do produto (slice de ProductPartner) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `ID` | `string` | Identificador único da parceria. |
| `Name` | `string` | Nome do parceiro ou coprodutor. |
| `Email` | `string` | E-mail do parceiro. |
| `Commission` | `ProductPartnerCommission` | Regra de comissão aplicada ao parceiro. |
| `Permission` | `ProductPartnerPermission` | Permissões operacionais concedidas ao parceiro sobre o produto. |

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
partners, _, err := client.MyEduzz.ListProductPartners(ctx, "prod-123")
if err != nil {
	return err
}
fmt.Println(len(partners))
```

### MyEduzz.ListProducts

Lista uma página de produtos cadastrados na conta MyEduzz.

**Quando usar:** Use para descobrir IDs, preços, meios de pagamento e status dos produtos.

**Rota da API:** `GET /myeduzz/v1/products`

```go
func (s *MyEduzzService) ListProducts(ctx context.Context, opts PageOptions) (Page[Product], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `(Page[Product], *Response, error)`. Devolve uma página de produtos (Page[Product]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListProducts(ctx, eduzz.PageOptions{Page: 1, ItemsPerPage: 20})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListSales

Lista uma página de vendas no MyEduzz com filtros por período, status, produto, afiliado, contrato e comprador.

**Quando usar:** Use para conciliar pedidos, consultar faturas pagas ou filtrar vendas por cliente.

**Rota da API:** `GET /myeduzz/v1/sales`

```go
func (s *MyEduzzService) ListSales(ctx context.Context, opts ListSalesOptions) (Page[Sale], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do intervalo de vendas. |
| `opts.EndDate` | `time.Time` | Não | Data final do intervalo de vendas. |
| `opts.ReferenceDate` | `string` | Não | Campo de data usado como referência no filtro (criação, pagamento ou crédito). |
| `opts.ContractID` | `int64` | Não | Filtra vendas vinculadas a uma assinatura específica. |
| `opts.Status` | `SaleStatus` | Não | Filtra pelo status financeiro da venda. |
| `opts.ProductID` | `int64` | Não | Filtra vendas de um produto específico. |
| `opts.AffiliateID` | `int64` | Não | Filtra vendas indicadas por um afiliado específico. |
| `opts.BuyerEmail` | `string` | Não | Filtra pelo e-mail do comprador. |
| `opts.BuyerDocument` | `string` | Não | Filtra pelo CPF ou CNPJ do comprador. |

**Retorno:** `(Page[Sale], *Response, error)`. Devolve uma página de vendas (Page[Sale]) com dados financeiros, comprador e produto, além dos metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListSales(ctx, eduzz.ListSalesOptions{Status: eduzz.SaleStatusPaid})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListSubscriptionInvoices

Lista as faturas vinculadas a uma assinatura específica no MyEduzz.

**Quando usar:** Use para ver o histórico de cobranças pagas, pendentes ou vencidas de um contrato.

**Rota da API:** `GET /myeduzz/v1/subscriptions/{id}/invoices`

```go
func (s *MyEduzzService) ListSubscriptionInvoices(ctx context.Context, id string) (ItemsEnvelope[SubscriptionInvoice], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(ItemsEnvelope[SubscriptionInvoice], *Response, error)`. Devolve o envelope com as faturas da assinatura (ItemsEnvelope[SubscriptionInvoice]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Items` | `[]T` | Lista de registros retornados pelo endpoint. |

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
res, _, err := client.MyEduzz.ListSubscriptionInvoices(ctx, "sub-123")
if err != nil {
	return err
}
fmt.Println(len(res.Items))
```

### MyEduzz.ListSubscriptions

Lista uma página de contratos de assinatura no MyEduzz com filtro por período.

**Quando usar:** Use para acompanhar assinaturas ativas, atrasadas ou canceladas na conta.

**Rota da API:** `GET /myeduzz/v1/subscriptions`

```go
func (s *MyEduzzService) ListSubscriptions(ctx context.Context, opts ListSubscriptionsOptions) (Page[Subscription], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período filtrado. |
| `opts.EndDate` | `time.Time` | Não | Data final do período filtrado. |
| `opts.FilterBy` | `string` | Não | Campo de data sobre o qual StartDate e EndDate são aplicados. |

**Retorno:** `(Page[Subscription], *Response, error)`. Devolve uma página de assinaturas (Page[Subscription]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListSubscriptions(ctx, eduzz.ListSubscriptionsOptions{})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ListTransfers

Lista uma página de transferências bancárias (saques) realizadas na conta MyEduzz.

**Quando usar:** Use para conferir repasses enviados para a conta bancária da empresa.

**Rota da API:** `GET /myeduzz/v1/financial/transfers`

```go
func (s *MyEduzzService) ListTransfers(ctx context.Context, opts PageOptions) (Page[Transfer], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `(Page[Transfer], *Response, error)`. Devolve uma página de transferências (Page[Transfer]) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Pages` | `int` | Quantidade total de páginas disponíveis. |
| `Page` | `int` | Número da página atual. |
| `ItemsPerPage` | `int` | Limite de registros por página aplicado. |
| `TotalItems` | `int` | Total geral de registros encontrados. |
| `Items` | `[]T` | Lista de registros retornados nesta página. |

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
page, _, err := client.MyEduzz.ListTransfers(ctx, eduzz.PageOptions{Page: 1, ItemsPerPage: 20})
if err != nil {
	return err
}
fmt.Println(page.TotalItems)
```

### MyEduzz.ProductCouponsIter

Percorre automaticamente todas as páginas de cupons de produtos no MyEduzz.

**Quando usar:** Use para auditar todos os cupons da conta sem controlar páginas manualmente.

**Rota da API:** Iterador local que chama MyEduzz.ListProductCoupons página a página até o fim.

```go
func (s *MyEduzzService) ProductCouponsIter(ctx context.Context, opts PageOptions) iter.Seq2[ProductCoupon, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `iter.Seq2[ProductCoupon, error]`. Devolve um iterador Go (iter.Seq2) que entrega um cupom por vez.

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
for cupom, err := range client.MyEduzz.ProductCouponsIter(ctx, eduzz.PageOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(cupom.Code)
}
```

### MyEduzz.ProductsIter

Percorre automaticamente todas as páginas de produtos do MyEduzz.

**Quando usar:** Use para carregar todo o catálogo de produtos sem gerenciar paginação.

**Rota da API:** Iterador local que chama MyEduzz.ListProducts página a página até o fim.

```go
func (s *MyEduzzService) ProductsIter(ctx context.Context, opts PageOptions) iter.Seq2[Product, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `iter.Seq2[Product, error]`. Devolve um iterador Go (iter.Seq2) que entrega um produto por vez.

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
for prod, err := range client.MyEduzz.ProductsIter(ctx, eduzz.PageOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(prod.ID, prod.Name)
}
```

### MyEduzz.ReactivateSubscription

Reativa uma assinatura cancelada ou suspensa no MyEduzz. Atenção: retoma cobranças recorrentes, pode avisar o cliente final e nunca repete automaticamente.

**Quando usar:** Use quando o assinante solicitar a retomada do contrato.

**Rota da API:** `POST /myeduzz/v1/subscriptions/{id}/reactivate`

```go
func (s *MyEduzzService) ReactivateSubscription(ctx context.Context, id string) (StatusMessage, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(StatusMessage, *Response, error)`. Devolve a mensagem de confirmação da reativação (StatusMessage) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Code` | `int` | Código de retorno devolvido pelo endpoint, quando presente. |
| `Message` | `string` | Mensagem textual confirmando o resultado da operação. |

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
msg, _, err := client.MyEduzz.ReactivateSubscription(ctx, "sub-123")
if err != nil {
	return err
}
fmt.Println(msg.Message)
```

### MyEduzz.SalesIter

Percorre automaticamente todas as páginas de vendas do MyEduzz que atendem aos filtros informados.

**Quando usar:** Use para exportar ou sincronizar um período inteiro de vendas sem controlar paginação.

**Rota da API:** Iterador local que chama MyEduzz.ListSales página a página até o fim.

```go
func (s *MyEduzzService) SalesIter(ctx context.Context, opts ListSalesOptions) iter.Seq2[Sale, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do intervalo de vendas. |
| `opts.EndDate` | `time.Time` | Não | Data final do intervalo de vendas. |
| `opts.ReferenceDate` | `string` | Não | Campo de data usado como referência no filtro (criação, pagamento ou crédito). |
| `opts.ContractID` | `int64` | Não | Filtra vendas vinculadas a uma assinatura específica. |
| `opts.Status` | `SaleStatus` | Não | Filtra pelo status financeiro da venda. |
| `opts.ProductID` | `int64` | Não | Filtra vendas de um produto específico. |
| `opts.AffiliateID` | `int64` | Não | Filtra vendas indicadas por um afiliado específico. |
| `opts.BuyerEmail` | `string` | Não | Filtra pelo e-mail do comprador. |
| `opts.BuyerDocument` | `string` | Não | Filtra pelo CPF ou CNPJ do comprador. |

**Retorno:** `iter.Seq2[Sale, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma venda do MyEduzz por vez.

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
for venda, err := range client.MyEduzz.SalesIter(ctx, eduzz.ListSalesOptions{Status: eduzz.SaleStatusPaid}) {
	if err != nil {
		return err
	}
	fmt.Println(venda.ID, venda.Status)
}
```

### MyEduzz.SalesSummary

Retorna o resumo financeiro consolidado das vendas no MyEduzz, incluindo ganho bruto, líquido, taxas e comissões.

**Quando usar:** Use em painéis de faturamento para obter totais consolidados sem somar venda por venda.

**Rota da API:** `GET /myeduzz/v1/sales/summary`

```go
func (s *MyEduzzService) SalesSummary(ctx context.Context, opts SalesSummaryOptions) (SalesSummary, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período consolidado. |
| `opts.EndDate` | `time.Time` | Não | Data final do período consolidado. |
| `opts.ContractID` | `int64` | Não | Restringe o resumo às vendas de uma assinatura. |
| `opts.ProductID` | `int64` | Não | Restringe o resumo a um produto específico. |
| `opts.AffiliateID` | `int64` | Não | Restringe o resumo às vendas de um afiliado. |
| `opts.Status` | `SaleStatus` | Não | Filtra o resumo por status de venda. |

**Retorno:** `(SalesSummary, *Response, error)`. Devolve o consolidado financeiro de vendas (SalesSummary) e os metadados HTTP.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Discount` | `Money` | Total de descontos concedidos no período. |
| `GrossGain` | `Money` | Soma do valor bruto das vendas. |
| `NetGain` | `Money` | Soma do valor líquido recebido pelo produtor. |
| `PartnersGain` | `Money` | Total pago em comissões para coprodutores e parceiros. |
| `AffiliatesGain` | `Money` | Total pago em comissões para afiliados. |
| `Fee` | `Money` | Total de taxas cobradas pela Eduzz. |
| `InstallmentSettlementFee` | `Money` | Total de taxas de liquidação de parcelamento. |
| `Others` | `Money` | Soma de outros ajustes financeiros. |
| `Total` | `Money` | Quantidade total de vendas consideradas no resumo. |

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
res, _, err := client.MyEduzz.SalesSummary(ctx, eduzz.SalesSummaryOptions{Status: eduzz.SaleStatusPaid})
if err != nil {
	return err
}
fmt.Println(res.Total, res.NetGain.Value)
```

### MyEduzz.SendCardChangeEmail

Dispara ao assinante um e-mail com link para cadastrar um novo cartão de crédito na assinatura. Atenção: envia mensagem diretamente ao cliente final e nunca repete automaticamente.

**Quando usar:** Use quando o cartão do cliente vence ou é recusado e você quer facilitar a atualização do pagamento.

**Rota da API:** `PUT /myeduzz/v1/subscriptions/{id}/send-card-change-email`

```go
func (s *MyEduzzService) SendCardChangeEmail(ctx context.Context, id string) (*Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `id` | `string` | Sim | Identificador único do recurso na rota da operação. |

**Retorno:** `(*Response, error)`. Devolve apenas os metadados da resposta HTTP confirmando o envio do e-mail.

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
resp, err := client.MyEduzz.SendCardChangeEmail(ctx, "sub-123")
if err != nil {
	return err
}
fmt.Println(resp.StatusCode)
```

### MyEduzz.SubscriptionsIter

Percorre automaticamente todas as páginas de assinaturas do MyEduzz.

**Quando usar:** Use para sincronizar toda a base de assinaturas com seu CRM ou ERP.

**Rota da API:** Iterador local que chama MyEduzz.ListSubscriptions página a página até o fim.

```go
func (s *MyEduzzService) SubscriptionsIter(ctx context.Context, opts ListSubscriptionsOptions) iter.Seq2[Subscription, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |
| `opts.StartDate` | `time.Time` | Não | Data inicial do período filtrado. |
| `opts.EndDate` | `time.Time` | Não | Data final do período filtrado. |
| `opts.FilterBy` | `string` | Não | Campo de data sobre o qual StartDate e EndDate são aplicados. |

**Retorno:** `iter.Seq2[Subscription, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma assinatura por vez.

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
for sub, err := range client.MyEduzz.SubscriptionsIter(ctx, eduzz.ListSubscriptionsOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(sub.ID, sub.Status)
}
```

### MyEduzz.TransfersIter

Percorre automaticamente todas as páginas de transferências bancárias do MyEduzz.

**Quando usar:** Use para reconciliar todo o histórico de saques sem gerenciar paginação.

**Rota da API:** Iterador local que chama MyEduzz.ListTransfers página a página até o fim.

```go
func (s *MyEduzzService) TransfersIter(ctx context.Context, opts PageOptions) iter.Seq2[Transfer, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go que controla cancelamento e tempo limite da requisição HTTP. |
| `opts.Page` | `int` | Não | Número da página desejada (começando em 1). |
| `opts.ItemsPerPage` | `int` | Não | Quantidade máxima de itens por página. |

**Retorno:** `iter.Seq2[Transfer, error]`. Devolve um iterador Go (iter.Seq2) que entrega uma transferência por vez.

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
for tr, err := range client.MyEduzz.TransfersIter(ctx, eduzz.PageOptions{}) {
	if err != nil {
		return err
	}
	fmt.Println(tr.ID)
}
```

