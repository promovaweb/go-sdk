# Transfers (Asaas SDK para Go)

Envio, consulta e cancelamento de transferências via Pix, TED bancária e entre contas Asaas.

### Transfers.All

Percorre automaticamente todas as páginas de transferências que atendem aos filtros.

**Quando usar:** Para conciliar todas as transferências da conta com seu controle financeiro.

**Rota da API:** `GET /v3/transfers`

```go
func (s *TransfersService) All(ctx context.Context, opts TransferListOptions) iter.Seq2[Transfer, error]
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.DateCreatedFrom` | `Date` | Não | Data inicial de criação para filtro (AAAA-MM-DD, inclusive). |
| `opts.DateCreatedTo` | `Date` | Não | Data final de criação para filtro (AAAA-MM-DD, inclusive). |
| `opts.TransferDateFrom` | `Date` | Não | Data inicial de transferência para filtro (AAAA-MM-DD, inclusive). |
| `opts.TransferDateTo` | `Date` | Não | Data final de transferência para filtro (AAAA-MM-DD, inclusive). |
| `opts.Type` | `string` | Não | Categoria ou modalidade do registro. |

**Retorno:** `iter.Seq2[Transfer, error]`. Retorna um iterador Go (iter.Seq2) sobre as transferências.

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
for item, err := range client.Transfers.All(ctx, asaas.TransferListOptions{ListOptions: asaas.ListOptions{Limit: 20}}) {
	if err != nil {
		return err
	}
	fmt.Println(item)
}
```

### Transfers.Cancel

Cancela uma transferência pendente ou agendada antes de ser enviada ao banco. Nunca é repetida automaticamente.

**Quando usar:** Para cancelar uma transferência agendada ou pendente antes que seja enviada ao banco.

**Rota da API:** `DELETE /v3/transfers/{id}/cancel`

```go
func (s *TransfersService) Cancel(ctx context.Context, id string) (Transfer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código da transferência a cancelar. |

**Retorno:** `(Transfer, *Response, error)`. Retorna a transferência atualizada como cancelada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Type` | `string` | Categoria ou modalidade do registro. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NetValue` | `*Money` | Valor líquido em reais após descontar taxas. |
| `Status` | `TransferStatus` | Situação atual do registro no seu ciclo de vida. |
| `TransferFee` | `*Money` | Tarifa cobrada pela transferência em reais. |
| `EffectiveDate` | `Date` | Data (ou data e hora) em que a operação foi efetivada ou programada para emissão. |
| `ScheduleDate` | `Date` | Data agendada para execução do pagamento ou transferência (AAAA-MM-DD). |
| `EndToEndIdentifier` | `string` | Identificador único de ponta a ponta (E2E) da transação no sistema Pix. |
| `Authorized` | `bool` | Indica se a transferência já foi autorizada. |
| `FailReason` | `string` | Motivo técnico da falha da transferência. |
| `BankAccount` | `*TransferBankAccount` | Dados bancários da conta de destino em transferências externas. |
| `Account` | `*TransferInternalAccount` | Número da conta bancária (sem dígito verificador). |
| `WalletID` | `string` | Código único da carteira Asaas usada em splits e transferências internas. |
| `TransactionReceiptURL` | `string` | Link para visualizar ou baixar o comprovante da operação. |
| `OperationType` | `TransferType` | Meio usado na transferência (PIX, TED ou INTERNAL). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `Recurring` | `string` | Sub-serviço de Pix Recorrente ou configuração de recorrência da transferência. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `IsAutomaticTransfer` | `bool` | Indica se a transferência foi disparada por saque automático. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, verifique em Get se CanBeCancelled é true.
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
res, _, err := client.Transfers.Cancel(ctx, "trf_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Transfers.Create

Inicia uma transferência via Pix (para chave Pix) ou TED (para conta bancária externa) usando o saldo da conta Asaas. Atenção: movimenta dinheiro saindo da sua conta e, após concluída, não pode ser desfeita. Nunca é repetida automaticamente em erro de rede.

**Quando usar:** Para sacar saldo ou pagar fornecedores enviando dinheiro por Pix ou TED bancária.

**Rota da API:** `POST /v3/transfers`

```go
func (s *TransfersService) Create(ctx context.Context, in TransferCreate) (Transfer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Value` | `Money` | Sim | Valor em reais da operação (ou código da opção selecionada). |
| `in.BankAccount.Bank.Code` | `string` | Sim | Código oficial do item (banco, tabela fiscal ou regime). |
| `in.BankAccount.AccountName` | `*string` | Não | Apelido salvo para identificar a conta bancária de destino. |
| `in.BankAccount.OwnerName` | `string` | Sim | Nome completo ou razão social do titular da conta bancária. |
| `in.BankAccount.OwnerBirthDate` | `*Date` | Não | Data de nascimento do titular da conta bancária (AAAA-MM-DD). |
| `in.BankAccount.CPFCNPJ` | `string` | Sim | CPF ou CNPJ, só com números. |
| `in.BankAccount.Agency` | `string` | Sim | Número da agência bancária. |
| `in.BankAccount.Account` | `string` | Sim | Número da conta bancária (sem dígito verificador). |
| `in.BankAccount.AccountDigit` | `string` | Sim | Dígito verificador do número da conta bancária. |
| `in.BankAccount.BankAccountType` | `*BankAccountType` | Não | Tipo da conta bancária destino: CONTA_CORRENTE ou CONTA_POUPANCA. |
| `in.BankAccount.ISPB` | `*string` | Não | Identificador de 8 dígitos da instituição financeira no Sistema de Pagamentos Brasileiro. |
| `in.OperationType` | `*TransferType` | Não | Meio usado na transferência (PIX, TED ou INTERNAL). |
| `in.PixAddressKey` | `*string` | Não | Chave Pix de destino da transferência. |
| `in.PixAddressKeyType` | `*PixKeyType` | Não | Tipo da chave Pix informada (CPF, CNPJ, EMAIL, PHONE ou EVP). |
| `in.Description` | `*string` | Não | Descrição legível do item, operação ou motivo. |
| `in.ScheduleDate` | `*Date` | Não | Data agendada para execução do pagamento ou transferência (AAAA-MM-DD). |
| `in.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `in.Recurring.Frequency` | `string` | Não | Frequência da recorrência (mensal, semanal, etc.). |
| `in.Recurring.Quantity` | `*int` | Não | Quantidade de unidades do item ou parcelas recorrentes. |

**Retorno:** `(Transfer, *Response, error)`. Retorna a transferência criada com status e identificador E2E (quando Pix).

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Type` | `string` | Categoria ou modalidade do registro. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NetValue` | `*Money` | Valor líquido em reais após descontar taxas. |
| `Status` | `TransferStatus` | Situação atual do registro no seu ciclo de vida. |
| `TransferFee` | `*Money` | Tarifa cobrada pela transferência em reais. |
| `EffectiveDate` | `Date` | Data (ou data e hora) em que a operação foi efetivada ou programada para emissão. |
| `ScheduleDate` | `Date` | Data agendada para execução do pagamento ou transferência (AAAA-MM-DD). |
| `EndToEndIdentifier` | `string` | Identificador único de ponta a ponta (E2E) da transação no sistema Pix. |
| `Authorized` | `bool` | Indica se a transferência já foi autorizada. |
| `FailReason` | `string` | Motivo técnico da falha da transferência. |
| `BankAccount` | `*TransferBankAccount` | Dados bancários da conta de destino em transferências externas. |
| `Account` | `*TransferInternalAccount` | Número da conta bancária (sem dígito verificador). |
| `WalletID` | `string` | Código único da carteira Asaas usada em splits e transferências internas. |
| `TransactionReceiptURL` | `string` | Link para visualizar ou baixar o comprovante da operação. |
| `OperationType` | `TransferType` | Meio usado na transferência (PIX, TED ou INTERNAL). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `Recurring` | `string` | Sub-serviço de Pix Recorrente ou configuração de recorrência da transferência. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `IsAutomaticTransfer` | `bool` | Indica se a transferência foi disparada por saque automático. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira saldo, chave Pix ou dados bancários. Em erro de rede ou 5xx, consulte List antes de tentar novamente para não transferir duas vezes.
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
valor, _ := asaas.ParseMoney("250.00", asaas.BRL)
tipo := asaas.TransferTypePix
chave := "fornecedor@example.com"
tipoChave := asaas.PixKeyTypeEmail
trf, _, err := client.Transfers.Create(ctx, asaas.TransferCreate{
	Value:             valor,
	OperationType:     &tipo,
	PixAddressKey:     &chave,
	PixAddressKeyType: &tipoChave,
})
if err != nil {
	return err
}
fmt.Println(trf.ID, trf.Status)
```

### Transfers.CreateInternal

Transfere saldo da sua conta para outra conta Asaas informando o walletId de destino. Atenção: movimenta dinheiro instantaneamente e não pode ser desfeito. Nunca é repetida automaticamente em erro de rede.

**Quando usar:** Para movimentar saldo instantaneamente da sua conta para outra conta Asaas pelo walletId.

**Rota da API:** `POST /v3/transfers/`

```go
func (s *TransfersService) CreateInternal(ctx context.Context, in TransferInternalCreate) (Transfer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `in.Value` | `Money` | Sim | Valor em reais da operação (ou código da opção selecionada). |
| `in.WalletID` | `string` | Sim | Código único da carteira Asaas usada em splits e transferências internas. |
| `in.ExternalReference` | `*string` | Não | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |

**Retorno:** `(Transfer, *Response, error)`. Retorna a transferência interna criada.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Type` | `string` | Categoria ou modalidade do registro. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NetValue` | `*Money` | Valor líquido em reais após descontar taxas. |
| `Status` | `TransferStatus` | Situação atual do registro no seu ciclo de vida. |
| `TransferFee` | `*Money` | Tarifa cobrada pela transferência em reais. |
| `EffectiveDate` | `Date` | Data (ou data e hora) em que a operação foi efetivada ou programada para emissão. |
| `ScheduleDate` | `Date` | Data agendada para execução do pagamento ou transferência (AAAA-MM-DD). |
| `EndToEndIdentifier` | `string` | Identificador único de ponta a ponta (E2E) da transação no sistema Pix. |
| `Authorized` | `bool` | Indica se a transferência já foi autorizada. |
| `FailReason` | `string` | Motivo técnico da falha da transferência. |
| `BankAccount` | `*TransferBankAccount` | Dados bancários da conta de destino em transferências externas. |
| `Account` | `*TransferInternalAccount` | Número da conta bancária (sem dígito verificador). |
| `WalletID` | `string` | Código único da carteira Asaas usada em splits e transferências internas. |
| `TransactionReceiptURL` | `string` | Link para visualizar ou baixar o comprovante da operação. |
| `OperationType` | `TransferType` | Meio usado na transferência (PIX, TED ou INTERNAL). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `Recurring` | `string` | Sub-serviço de Pix Recorrente ou configuração de recorrência da transferência. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `IsAutomaticTransfer` | `bool` | Indica se a transferência foi disparada por saque automático. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, confira saldo e walletId. Em erro de rede ou 5xx, consulte List antes de tentar novamente.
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
valor, _ := asaas.ParseMoney("120.00", asaas.BRL)
trf, _, err := client.Transfers.CreateInternal(ctx, asaas.TransferInternalCreate{
	Value:    valor,
	WalletID: "wal_000001234567",
})
if err != nil {
	return err
}
fmt.Println(trf.ID, trf.Status)
```

### Transfers.Get

Consulta os detalhes de uma transferência pelo código dela.

**Quando usar:** Para acompanhar o status bancário, taxa e comprovante de uma transferência já solicitada.

**Rota da API:** `GET /v3/transfers/{id}`

```go
func (s *TransfersService) Get(ctx context.Context, id string) (Transfer, *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `id` | `string` | Sim | Código único da transferência no Asaas. |

**Retorno:** `(Transfer, *Response, error)`. Retorna valor, status, taxa, destino e comprovante da transferência.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo do recurso devolvido pela API do Asaas. |
| `ID` | `string` | Código único do registro no Asaas. |
| `Type` | `string` | Categoria ou modalidade do registro. |
| `DateCreated` | `Date` | Data (ou data e hora) de criação do registro no Asaas. |
| `Value` | `Money` | Valor em reais da operação (ou código da opção selecionada). |
| `NetValue` | `*Money` | Valor líquido em reais após descontar taxas. |
| `Status` | `TransferStatus` | Situação atual do registro no seu ciclo de vida. |
| `TransferFee` | `*Money` | Tarifa cobrada pela transferência em reais. |
| `EffectiveDate` | `Date` | Data (ou data e hora) em que a operação foi efetivada ou programada para emissão. |
| `ScheduleDate` | `Date` | Data agendada para execução do pagamento ou transferência (AAAA-MM-DD). |
| `EndToEndIdentifier` | `string` | Identificador único de ponta a ponta (E2E) da transação no sistema Pix. |
| `Authorized` | `bool` | Indica se a transferência já foi autorizada. |
| `FailReason` | `string` | Motivo técnico da falha da transferência. |
| `BankAccount` | `*TransferBankAccount` | Dados bancários da conta de destino em transferências externas. |
| `Account` | `*TransferInternalAccount` | Número da conta bancária (sem dígito verificador). |
| `WalletID` | `string` | Código único da carteira Asaas usada em splits e transferências internas. |
| `TransactionReceiptURL` | `string` | Link para visualizar ou baixar o comprovante da operação. |
| `OperationType` | `TransferType` | Meio usado na transferência (PIX, TED ou INTERNAL). |
| `Description` | `string` | Descrição legível do item, operação ou motivo. |
| `Recurring` | `string` | Sub-serviço de Pix Recorrente ou configuração de recorrência da transferência. |
| `ExternalReference` | `string` | Código de referência no seu próprio sistema (ERP, pedido ou contrato). |
| `IsAutomaticTransfer` | `bool` | Indica se a transferência foi disparada por saque automático. |

**Erros para tratar:**

- `APIError`: Se receber ErrNotFound, confira o código da transferência.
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
res, _, err := client.Transfers.Get(ctx, "trf_000001234567")
if err != nil {
	return err
}
fmt.Println(res)
```

### Transfers.List

Lista em páginas as transferências feitas ou agendadas na conta.

**Quando usar:** Para consultar em páginas as transferências feitas ou agendadas em um período.

**Rota da API:** `GET /v3/transfers`

```go
func (s *TransfersService) List(ctx context.Context, opts TransferListOptions) (Page[Transfer], *Response, error)
```

| Parâmetro | Tipo | Obrigatório | Descrição |
| --- | --- | --- | --- |
| `ctx` | `context.Context` | Sim | Contexto Go usado para cancelar a requisição ou aplicar prazo máximo de execução. |
| `opts.Limit` | `int` | Não | Quantidade máxima de itens por página (até 100). |
| `opts.Offset` | `int` | Não | Quantidade de itens iniciais pulados para avançar nas páginas. |
| `opts.MaxPages` | `int` | Não | Teto máximo de páginas lidas pelos iteradores All* (padrão 10.000). |
| `opts.DateCreatedFrom` | `Date` | Não | Data inicial de criação para filtro (AAAA-MM-DD, inclusive). |
| `opts.DateCreatedTo` | `Date` | Não | Data final de criação para filtro (AAAA-MM-DD, inclusive). |
| `opts.TransferDateFrom` | `Date` | Não | Data inicial de transferência para filtro (AAAA-MM-DD, inclusive). |
| `opts.TransferDateTo` | `Date` | Não | Data final de transferência para filtro (AAAA-MM-DD, inclusive). |
| `opts.Type` | `string` | Não | Categoria ou modalidade do registro. |

**Retorno:** `(Page[Transfer], *Response, error)`. Retorna uma página de transferências.

| Campo do retorno | Tipo | Descrição |
| --- | --- | --- |
| `Object` | `string` | Tipo da coleção retornado pela API ("list"). |
| `HasMore` | `bool` | Indica se existem mais páginas após esta. |
| `TotalCount` | `int` | Quantidade total de registros que atendem aos filtros. |
| `Limit` | `int` | Tamanho de página aplicado na consulta. |
| `Offset` | `int` | Deslocamento aplicado na consulta. |
| `Data` | `[]T` | Lista de itens desta página. |

**Erros para tratar:**

- `APIError`: Se receber ErrBadRequest, revise o formato das datas e o tipo informado.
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
page, _, err := client.Transfers.List(ctx, asaas.TransferListOptions{ListOptions: asaas.ListOptions{Limit: 20}})
if err != nil {
	return err
}
fmt.Println(len(page.Data), page.HasMore)
```

